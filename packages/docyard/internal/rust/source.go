package rust

import (
	"regexp"
	"strings"
)

// sourceLines returns the lines of a source file named as in rustdoc spans, or
// nil when no reader is configured or the file cannot be read.
func (n *normalizer) sourceLines(file string) []string {
	if n.opts.ReadSource == nil {
		return nil
	}
	if lines, ok := n.srcCache[file]; ok {
		return lines
	}
	var lines []string
	if data, ok := n.opts.ReadSource(file); ok {
		lines = strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	}
	n.srcCache[file] = lines
	return lines
}

// spanText returns the source text a span covers, "" when it is unavailable.
// Columns are one-based and count characters.
func (n *normalizer) spanText(sp *rdSpan) string {
	if sp == nil {
		return ""
	}
	lines := n.sourceLines(sp.Filename)
	bl, bc, el, ec := sp.Begin[0], sp.Begin[1], sp.End[0], sp.End[1]
	if bl < 1 || el < bl || el > len(lines) {
		return ""
	}
	var b strings.Builder
	for l := bl; l <= el; l++ {
		runes := []rune(lines[l-1])
		from, to := 0, len(runes)
		if l == bl {
			from = min(max(bc-1, 0), len(runes))
		}
		if l == el {
			to = min(max(ec-1, from), len(runes))
		}
		b.WriteString(string(runes[from:to]))
		if l < el {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// initializer returns the expression after the "=" of a const or static
// declaration as written in the source, on one line; "" when the source is
// unavailable, the declaration has no initializer, or the expression is long.
func (n *normalizer) initializer(sp *rdSpan) string {
	text := n.spanText(sp)
	if text == "" {
		return ""
	}
	depth := 0
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '(', '[', '{', '<':
			depth++
		case ')', ']', '}':
			depth--
		case '>':
			if i == 0 || text[i-1] != '-' {
				depth--
			}
		case '=':
			next := byte(0)
			if i+1 < len(text) {
				next = text[i+1]
			}
			if depth != 0 || next == '=' || next == '>' || (i > 0 && (text[i-1] == '!' || text[i-1] == '<' || text[i-1] == '>')) {
				continue
			}
			expr := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(text[i+1:]), ";"))
			expr = strings.Join(strings.Fields(expr), " ")
			if expr == "" || len(expr) > 200 {
				return ""
			}
			return expr
		}
	}
	return ""
}

// declaredAt returns the position of the "mod name;" declaration of an
// out-of-line module in its parent's file.
func (n *normalizer) declaredAt(parentFile, name string) (line int, ok bool) {
	re := regexp.MustCompile(`^\s*(?:#\[[^\]]*\]\s*)*(?:pub(?:\([^)]*\))?\s+)?mod\s+` + regexp.QuoteMeta(name) + `\s*;`)
	for i, l := range n.sourceLines(parentFile) {
		if re.MatchString(l) {
			return i + 1, true
		}
	}
	return 0, false
}
