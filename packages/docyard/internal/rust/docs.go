package rust

import (
	"regexp"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

// linkResolver maps the key of a rustdoc link (as rustdoc recorded it in the
// item's links map) to a destination. ok is false for keys that are not
// intra-doc links; an empty destination means the target is known but has no
// page or URL, so only the link text survives.
type linkResolver func(key string) (dest string, ok bool)

var (
	fenceOpenRE = regexp.MustCompile("^( {0,3})(`{3,}|~{3,})[ \t]*(.*)$")
	refDefRE    = regexp.MustCompile(`^ {0,3}\[([^\]]+)\]:\s*(\S+)(?:\s+.*)?$`)
	editionRE   = regexp.MustCompile(`^edition\d{4}$`)
	errorCodeRE = regexp.MustCompile(`^E\d{4}$`)
	docLinkRE   = regexp.MustCompile(`\[([^\]]*)\]\(docyard:([^)\s#]*)\)`)
)

// fenceChar returns the fence marker of a line that opens or closes a code
// fence, "" for any other line.
func fenceMarker(line string) (marker, info string) {
	m := fenceOpenRE.FindStringSubmatch(line)
	if m == nil {
		return "", ""
	}
	return m[2], strings.TrimSpace(m[3])
}

// rewriteLinks replaces every intra-doc link that resolve knows with a link to
// its destination (or with its text when it has none), leaving code and
// ordinary links untouched. Reference definitions for rewritten links are
// dropped, since their uses are now inline.
func rewriteLinks(text string, resolve linkResolver) string {
	lines := strings.Split(text, "\n")
	defs := map[string]string{}
	var fence string
	for _, line := range lines {
		if fence != "" {
			if m, info := fenceMarker(line); m != "" && m[0] == fence[0] && len(m) >= len(fence) && info == "" {
				fence = ""
			}
			continue
		}
		if m, _ := fenceMarker(line); m != "" {
			fence = m
			continue
		}
		if m := refDefRE.FindStringSubmatch(line); m != nil {
			defs[m[1]] = m[2]
		}
	}

	var out []string
	fence = ""
	for _, line := range lines {
		if fence != "" {
			out = append(out, line)
			if m, info := fenceMarker(line); m != "" && m[0] == fence[0] && len(m) >= len(fence) && info == "" {
				fence = ""
			}
			continue
		}
		if m, _ := fenceMarker(line); m != "" {
			fence = m
			out = append(out, line)
			continue
		}
		if m := refDefRE.FindStringSubmatch(line); m != nil {
			if _, ok := resolve(m[2]); ok {
				continue
			}
		}
		out = append(out, rewriteInline(line, defs, resolve))
	}
	return strings.Join(out, "\n")
}

func rewriteInline(line string, defs map[string]string, resolve linkResolver) string {
	var b strings.Builder
	link := func(label, dest string) string {
		if dest == "" {
			return label
		}
		return "[" + label + "](" + dest + ")"
	}
	for i := 0; i < len(line); {
		switch c := line[i]; {
		case c == '\\' && i+1 < len(line):
			b.WriteString(line[i : i+2])
			i += 2
		case c == '`':
			end := codeSpanEnd(line, i)
			b.WriteString(line[i:end])
			i = end
		case c == '[' && !(i > 0 && line[i-1] == '!'):
			closeAt := matchBracket(line, i)
			if closeAt < 0 {
				b.WriteByte(c)
				i++
				continue
			}
			label := line[i+1 : closeAt]
			after := closeAt + 1
			switch {
			case after < len(line) && line[after] == '(':
				endp := matchParen(line, after)
				if endp < 0 {
					b.WriteString(line[i:after])
					i = after
					continue
				}
				if dest, ok := resolve(destKey(line[after+1 : endp])); ok {
					b.WriteString(link(label, dest))
				} else {
					b.WriteString(line[i : endp+1])
				}
				i = endp + 1
			case after < len(line) && line[after] == '[':
				endr := matchBracket(line, after)
				if endr < 0 {
					b.WriteString(line[i:after])
					i = after
					continue
				}
				key := line[after+1 : endr]
				if key == "" {
					key = label
				}
				if d, ok := defs[key]; ok {
					key = d
				}
				if dest, ok := resolve(key); ok {
					b.WriteString(link(label, dest))
				} else {
					b.WriteString(line[i : endr+1])
				}
				i = endr + 1
			default:
				key := label
				if d, ok := defs[key]; ok {
					key = d
				}
				if dest, ok := resolve(key); ok {
					b.WriteString(link(label, dest))
					i = closeAt + 1
				} else {
					b.WriteByte('[')
					i++
				}
			}
		default:
			b.WriteByte(c)
			i++
		}
	}
	return b.String()
}

// destKey is the key rustdoc uses for a "(dest title)" link destination.
func destKey(dest string) string {
	dest = strings.TrimSpace(dest)
	if strings.HasPrefix(dest, "<") {
		if end := strings.Index(dest, ">"); end > 0 {
			return dest[1:end]
		}
	}
	if i := strings.IndexAny(dest, " \t"); i >= 0 {
		dest = dest[:i]
	}
	return dest
}

// codeSpanEnd returns the end of the code span that starts at line[i], or the
// end of the backtick run when it is never closed.
func codeSpanEnd(line string, i int) int {
	n := 0
	for i+n < len(line) && line[i+n] == '`' {
		n++
	}
	for j := i + n; j < len(line); {
		if line[j] != '`' {
			j++
			continue
		}
		k := 0
		for j+k < len(line) && line[j+k] == '`' {
			k++
		}
		if k == n {
			return j + k
		}
		j += k
	}
	return i + n
}

// matchBracket returns the index of the "]" that closes the "[" at line[i],
// or -1.
func matchBracket(line string, i int) int {
	depth := 0
	for j := i; j < len(line); j++ {
		switch line[j] {
		case '\\':
			j++
		case '`':
			j = codeSpanEnd(line, j) - 1
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				return j
			}
		}
	}
	return -1
}

// matchParen returns the index of the ")" that closes the "(" at line[i], or
// -1.
func matchParen(line string, i int) int {
	depth := 0
	for j := i; j < len(line); j++ {
		switch line[j] {
		case '\\':
			j++
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return j
			}
		}
	}
	return -1
}

// docParts is the documentation of one item, split into the schema's fields.
type docParts struct {
	Summary     string
	Description string
	Examples    []schema.Example
	Sections    []schema.Section
}

// splitDocs splits rustdoc Markdown (links already rewritten) into the first
// paragraph, the examples, the Errors, Panics, and Safety sections, and the
// rest. The examples and sections leave the description, so no fact appears
// twice.
func splitDocs(text string) docParts {
	text = strings.ReplaceAll(strings.TrimSpace(text), "\r\n", "\n")
	if text == "" {
		return docParts{}
	}
	type chunk struct {
		title string
		lines []string
	}
	chunks := []chunk{{}}
	var fence string
	for _, line := range strings.Split(text, "\n") {
		if fence != "" {
			if m, info := fenceMarker(line); m != "" && m[0] == fence[0] && len(m) >= len(fence) && info == "" {
				fence = ""
			}
		} else if m, _ := fenceMarker(line); m != "" {
			fence = m
		} else if t, ok := topHeading(line); ok {
			chunks = append(chunks, chunk{title: t})
			continue
		}
		last := &chunks[len(chunks)-1]
		last.lines = append(last.lines, line)
	}

	var parts docParts
	var desc []string
	summary, rest := firstParagraph(chunks[0].lines)
	parts.Summary = schema.CleanInline(summary)
	desc = append(desc, strings.Join(rest, "\n"))

	for _, c := range chunks[1:] {
		body := strings.Join(c.lines, "\n")
		switch strings.ToLower(c.title) {
		case "examples", "example":
			examples, trailing := parseExamples(c.lines)
			parts.Examples = append(parts.Examples, examples...)
			if t := strings.TrimSpace(trailing); t != "" {
				desc = append(desc, t)
			}
		case "errors":
			parts.Sections = append(parts.Sections, section("errors", body))
		case "panics":
			parts.Sections = append(parts.Sections, section("panics", body))
		case "safety":
			parts.Sections = append(parts.Sections, section("safety", body))
		default:
			desc = append(desc, "# "+c.title+"\n"+body)
		}
	}
	parts.Description = schema.CleanMarkdown(normalizeFences(strings.Join(nonEmpty(desc), "\n\n")))
	return parts
}

func nonEmpty(in []string) []string {
	var out []string
	for _, s := range in {
		if strings.TrimSpace(s) != "" {
			out = append(out, strings.TrimSpace(s))
		}
	}
	return out
}

func section(kind, body string) schema.Section {
	return schema.Section{Kind: kind, Markdown: schema.CleanMarkdown(normalizeFences(body))}
}

// topHeading recognizes the level-1 heading of a rustdoc section.
func topHeading(line string) (string, bool) {
	if !strings.HasPrefix(line, "# ") {
		return "", false
	}
	title := strings.TrimSpace(strings.TrimRight(strings.TrimSpace(line[2:]), "#"))
	return title, title != ""
}

// firstParagraph returns the first paragraph as one line, and the lines after
// it. A text that opens with a fence, heading, or table has no summary.
func firstParagraph(lines []string) (string, []string) {
	i := 0
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	if i == len(lines) {
		return "", nil
	}
	first := strings.TrimSpace(lines[i])
	if m, _ := fenceMarker(lines[i]); m != "" || strings.HasPrefix(first, "#") || strings.HasPrefix(first, "|") {
		return "", lines[i:]
	}
	j := i
	for j < len(lines) && strings.TrimSpace(lines[j]) != "" {
		j++
	}
	return strings.Join(lines[i:j], " "), lines[j:]
}

// parseExamples turns the body of an "# Examples" section into examples:
// every fenced block is one, the prose before it is its Text, and a heading of
// level two or deeper before it is its Title. Prose after the last block is
// returned unattached.
func parseExamples(lines []string) ([]schema.Example, string) {
	var (
		out     []schema.Example
		prose   []string
		title   string
		fence   string
		info    string
		code    []string
		indent  string
		inFence bool
	)
	takeText := func() string {
		t := strings.TrimSpace(strings.Join(prose, "\n"))
		prose = nil
		if t == "" {
			return ""
		}
		return schema.CleanMarkdown(normalizeFences(t))
	}
	for _, line := range lines {
		if inFence {
			if m, i := fenceMarker(line); m != "" && m[0] == fence[0] && len(m) >= len(fence) && i == "" {
				inFence = false
				fi := parseFenceInfo(info)
				body := strings.Join(code, "\n")
				if fi.Lang == "rust" {
					body = stripHidden(body)
				}
				body = strings.Trim(body, "\n")
				if strings.TrimSpace(body) != "" {
					out = append(out, schema.Example{Title: title, Text: takeText(), Code: body, Language: fi.Lang, Flags: fi.Flags})
				}
				title, code = "", nil
				continue
			}
			code = append(code, strings.TrimPrefix(line, indent))
			continue
		}
		if m, i := fenceMarker(line); m != "" {
			inFence, fence, info = true, m, i
			indent = line[:len(line)-len(strings.TrimLeft(line, " "))]
			code = nil
			continue
		}
		if t := strings.TrimSpace(line); strings.HasPrefix(t, "##") {
			title = strings.TrimSpace(strings.TrimLeft(t, "#"))
			continue
		}
		prose = append(prose, line)
	}
	return out, strings.Join(prose, "\n")
}

type fenceInfo struct {
	Lang  string
	Flags []string
}

// parseFenceInfo reads the info string of a rustdoc code fence: the language
// (rust when absent) and the doctest flags in kebab case.
func parseFenceInfo(info string) fenceInfo {
	fi := fenceInfo{Lang: "rust"}
	have := map[string]bool{}
	for _, tok := range strings.FieldsFunc(info, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' }) {
		tok = strings.TrimPrefix(strings.Trim(tok, "{}"), ".")
		switch {
		case tok == "no_run":
			have["no-run"] = true
		case tok == "should_panic":
			have["should-panic"] = true
		case tok == "compile_fail":
			have["compile-fail"] = true
		case tok == "ignore" || strings.HasPrefix(tok, "ignore-"):
			have["ignore"] = true
		case tok == "rust" || tok == "rs" || tok == "test_harness" || tok == "standalone_crate",
			editionRE.MatchString(tok), errorCodeRE.MatchString(tok), tok == "":
		default:
			fi.Lang = strings.ToLower(tok)
		}
	}
	for _, f := range []string{"no-run", "should-panic", "compile-fail", "ignore"} {
		if have[f] {
			fi.Flags = append(fi.Flags, f)
		}
	}
	return fi
}

// stripHidden removes the lines rustdoc hides from rendered examples: those
// that are "#" or start with "# ". A line starting with "##" shows as "#".
func stripHidden(code string) string {
	var out []string
	for _, line := range strings.Split(code, "\n") {
		t := strings.TrimLeft(line, " \t")
		pad := line[:len(line)-len(t)]
		switch {
		case t == "#" || strings.HasPrefix(t, "# "):
			continue
		case strings.HasPrefix(t, "##"):
			out = append(out, pad+t[1:])
		default:
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}

// normalizeFences gives every code fence of Markdown its language: rust for an
// untagged block (as rustdoc treats it), the stated one otherwise, with
// doctest flags removed and hidden lines stripped from Rust blocks.
func normalizeFences(text string) string {
	lines := strings.Split(text, "\n")
	var out, body []string
	var fence, open, openIndent string
	for _, line := range lines {
		if fence != "" {
			if m, info := fenceMarker(line); m != "" && m[0] == fence[0] && len(m) >= len(fence) && info == "" {
				fi := parseFenceInfo(open)
				joined := strings.Join(body, "\n")
				if fi.Lang == "rust" {
					joined = stripHidden(joined)
				}
				out = append(out, openIndent+fence+fi.Lang)
				if joined != "" || len(body) > 0 {
					out = append(out, strings.Split(joined, "\n")...)
				}
				out = append(out, line)
				fence = ""
				continue
			}
			body = append(body, line)
			continue
		}
		if m, info := fenceMarker(line); m != "" {
			fence, open, body = m, info, nil
			openIndent = line[:len(line)-len(strings.TrimLeft(line, " "))]
			continue
		}
		out = append(out, line)
	}
	if fence != "" { // an unclosed fence runs to the end of the text
		fi := parseFenceInfo(open)
		out = append(out, openIndent+fence+fi.Lang)
		out = append(out, body...)
	}
	return strings.Join(out, "\n")
}

// docLink is a link to a documented item found in rewritten Markdown.
type docLink struct {
	Label string
	ID    string
}

// docLinks lists the links to documented items in Markdown, in order and
// without repeats.
func docLinks(markdown string) []docLink {
	var out []docLink
	seen := map[string]bool{}
	for _, m := range docLinkRE.FindAllStringSubmatch(markdown, -1) {
		if seen[m[2]] {
			continue
		}
		seen[m[2]] = true
		out = append(out, docLink{Label: strings.Trim(m[1], "`"), ID: m[2]})
	}
	return out
}
