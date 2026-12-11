package schema

import (
	"regexp"
	"strings"
)

// CleanMarkdown makes prose of unknown provenance satisfy the markup contract
// of the schema, without otherwise interpreting it.
//
//   - Code fences without a language get "text".
//   - Indented code blocks become fenced "text" blocks.
//   - Headings shallower than level 4, ATX or underlined, become ATX headings
//     shifted down to start at level 4.
//   - A "<" that would start raw HTML outside code is escaped.
//
// Extractors whose source markup is already Markdown use it as the last step;
// it is idempotent.
func CleanMarkdown(text string) string {
	text = strings.ReplaceAll(strings.TrimSpace(text), "\r\n", "\n")
	if text == "" {
		return ""
	}
	lines := strings.Split(text, "\n")
	info := classify(lines)

	shallowest := 7
	for _, l := range info {
		if (l.kind == lineATX || l.kind == lineSetext) && l.level < shallowest {
			shallowest = l.level
		}
	}
	shift := 0
	if shallowest < 4 {
		shift = 4 - shallowest
	}

	var out []string
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		switch info[i].kind {
		case lineFenceOpen:
			if info[i].info == "" {
				m := fenceRE.FindStringSubmatch(line)
				line = line[:len(line)-len(m[2])] + "text"
			}
			out = append(out, line)
		case lineFenceBody, lineFenceClose:
			out = append(out, line)
		case lineIndented:
			end := i
			for k := i; k < len(lines) && (info[k].kind == lineIndented || (info[k].kind == lineBlank && nextIsIndented(info, k))); k++ {
				end = k
			}
			out = append(out, "```text")
			for k := i; k <= end; k++ {
				out = append(out, dedent(lines[k]))
			}
			out = append(out, "```")
			i = end
		case lineATX:
			level := min(info[i].level+shift, 6)
			rest := strings.TrimLeft(lines[i], " ")
			out = append(out, escapeHTML(strings.Repeat("#", level)+rest[info[i].level:]))
		case lineSetext:
			// The whole underlined paragraph is the heading's text.
			var words []string
			k := i
			for ; info[k].kind == lineSetext; k++ {
				words = append(words, strings.TrimSpace(lines[k]))
			}
			level := min(info[i].level+shift, 6)
			out = append(out, escapeHTML(strings.Repeat("#", level)+" "+strings.Join(words, " ")))
			i = k // skips the underline too
		default:
			out = append(out, escapeHTML(line))
		}
	}
	return strings.Join(out, "\n")
}

func nextIsIndented(info []lineInfo, from int) bool {
	for k := from; k < len(info); k++ {
		switch info[k].kind {
		case lineBlank:
		case lineIndented:
			return true
		default:
			return false
		}
	}
	return false
}

// dedent removes one level of code indentation: up to four spaces or a tab.
func dedent(line string) string {
	if strings.HasPrefix(line, "\t") {
		return line[1:]
	}
	n := 0
	for n < 4 && n < len(line) && line[n] == ' ' {
		n++
	}
	return line[n:]
}

// CleanInline makes text fit a one-line field such as a summary: whitespace
// runs collapse to single spaces and raw HTML is escaped.
func CleanInline(text string) string {
	return escapeHTML(strings.Join(strings.Fields(text), " "))
}

type lineKind int

const (
	lineBlank      lineKind = iota
	lineText                // paragraph, list, quote, table, or other prose
	lineATX                 // ATX heading ("## Title")
	lineSetext              // paragraph line that an underline turns into a heading
	lineUnderline           // the === or --- line of a setext heading
	lineFenceOpen           // opening code fence
	lineFenceBody           // line inside a fence
	lineFenceClose          // closing code fence
	lineIndented            // line of an indented code block
)

type lineInfo struct {
	kind  lineKind
	level int    // heading level of lineATX and lineSetext
	info  string // info string of lineFenceOpen
}

var (
	fenceRE     = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})[ \t]*(.*)$")
	atxRE       = regexp.MustCompile(`^ {0,3}(#{1,6})(?:[ \t]|$)`)
	underlineRE = regexp.MustCompile(`^ {0,3}(=+|-+)[ \t]*$`)
	listItemRE  = regexp.MustCompile(`^ {0,3}(?:[-*+]|[0-9]{1,9}[.)])(?:[ \t]|$)`)
	htmlRE      = regexp.MustCompile(`</?[A-Za-z][A-Za-z0-9-]*(?:\s[^<>]*)?/?>|<!--|<\?|<![A-Za-z]`)
	docLinkRE   = regexp.MustCompile(`\]\(docyard:([^)\s#]*)(?:#[^)\s]*)?\)|<docyard:([^>\s#]*)>`)
)

// classify labels every line of a Markdown text by the block it belongs to.
// It knows exactly the constructs the markup contract restricts: fences,
// headings of both kinds, and indented code.
func classify(lines []string) []lineInfo {
	info := make([]lineInfo, len(lines))
	fence := ""
	prevBlank, inIndented, inList := true, false, false
	for i, line := range lines {
		if fence != "" {
			m := fenceRE.FindStringSubmatch(line)
			if m != nil && m[1][0] == fence[0] && len(m[1]) >= len(fence) && strings.TrimSpace(m[2]) == "" {
				info[i].kind = lineFenceClose
				fence = ""
			} else {
				info[i].kind = lineFenceBody
			}
			continue
		}
		if strings.TrimSpace(line) == "" {
			info[i].kind = lineBlank
			prevBlank = true
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if strings.HasPrefix(line, "\t") {
			indent = 4
		}
		wasBlank := prevBlank
		prevBlank = false

		if m := fenceRE.FindStringSubmatch(line); m != nil {
			fence = m[1]
			info[i] = lineInfo{kind: lineFenceOpen, info: strings.TrimSpace(m[2])}
			inIndented = false
			continue
		}
		if indent >= 4 && (wasBlank || inIndented) && !inList {
			info[i].kind = lineIndented
			inIndented = true
			continue
		}
		inIndented = false
		if m := atxRE.FindStringSubmatch(line); m != nil {
			info[i] = lineInfo{kind: lineATX, level: len(m[1])}
			inList = false
			continue
		}
		if m := underlineRE.FindStringSubmatch(line); m != nil && i > 0 && info[i-1].kind == lineText && !wasBlank {
			level := 1
			if m[1][0] == '-' {
				level = 2
			}
			info[i].kind = lineUnderline
			for k := i - 1; k >= 0 && info[k].kind == lineText && !listItemRE.MatchString(lines[k]); k-- {
				info[k] = lineInfo{kind: lineSetext, level: level}
			}
			continue
		}
		info[i].kind = lineText
		switch {
		case listItemRE.MatchString(line):
			inList = true
		case wasBlank && indent == 0:
			inList = false
		}
	}
	return info
}

// codeSpans returns the [start, end) byte ranges of the inline code spans of a
// line: a run of n backticks up to the next run of exactly n. Unmatched runs
// are literal text.
func codeSpans(line string) [][2]int {
	var spans [][2]int
	for i := 0; i < len(line); {
		if line[i] != '`' {
			i++
			continue
		}
		n := 0
		for i+n < len(line) && line[i+n] == '`' {
			n++
		}
		end := -1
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
				end = j + k
				break
			}
			j += k
		}
		if end < 0 {
			i += n
			continue
		}
		spans = append(spans, [2]int{i, end})
		i = end
	}
	return spans
}

// stripCodeSpans removes inline code spans from a line.
func stripCodeSpans(line string) string {
	var out strings.Builder
	prev := 0
	for _, s := range codeSpans(line) {
		out.WriteString(line[prev:s[0]])
		prev = s[1]
	}
	out.WriteString(line[prev:])
	return out.String()
}

// escapeHTML puts a backslash before every "<" outside code spans that would
// start raw HTML.
func escapeHTML(line string) string {
	if !strings.Contains(line, "<") {
		return line
	}
	escape := func(s string) string {
		var b strings.Builder
		prev := 0
		for _, m := range htmlRE.FindAllStringIndex(s, -1) {
			b.WriteString(s[prev:m[0]])
			if m[0] == 0 || s[m[0]-1] != '\\' {
				b.WriteByte('\\')
			}
			prev = m[0]
		}
		b.WriteString(s[prev:])
		return b.String()
	}
	var out strings.Builder
	prev := 0
	for _, s := range codeSpans(line) {
		out.WriteString(escape(line[prev:s[0]]))
		out.WriteString(line[s[0]:s[1]])
		prev = s[1]
	}
	out.WriteString(escape(line[prev:]))
	return out.String()
}
