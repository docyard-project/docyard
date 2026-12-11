package openapi

import (
	"fmt"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

// Type strings
//
// A schema becomes one type string in the notation the theme links by Refs:
//
//	$ref to a component schema   Widget
//	format                       string (uuid), integer (int64)
//	array                        Widget[], (A | B)[], [number, number] for a tuple
//	nullable, type [T, "null"]   string | null
//	enum, const                  "red" | "green", 3
//	object with properties       { id: string, note?: string | null } (two levels)
//	typed additionalProperties   map<string, T>
//	allOf                        A & B
//	oneOf, anyOf                 A | B
//
// Names of component schemas are the only text that resolves to items; every
// name rendered is recorded on the typer, and the item's Refs list them.

const (
	componentSchemas = "#/components/schemas/"
	maxInlineDepth   = 2
	maxRefHops       = 8
)

// typer renders schema nodes to type strings and remembers which component
// schemas the strings name, for the item's Refs.
type typer struct {
	d     *doc
	names []string
	named map[string]bool
	stack []string
}

func (d *doc) newTyper() *typer { return &typer{d: d, named: map[string]bool{}} }

func (t *typer) note(name string) {
	if !t.named[name] {
		t.named[name] = true
		t.names = append(t.names, name)
	}
}

// refs returns the Ref entries for the names rendered so far.
func (t *typer) refs() []schema.Ref {
	var out []schema.Ref
	for _, n := range t.names {
		if id, ok := t.d.schemaIDs[n]; ok {
			out = append(out, schema.Ref{Text: n, ID: id})
		}
	}
	return out
}

// schemaName returns the component schema a $ref points at directly, if it is
// one.
func schemaName(ref string) (string, bool) {
	rest, ok := strings.CutPrefix(ref, componentSchemas)
	if !ok || rest == "" || strings.Contains(rest, "/") {
		return "", false
	}
	return strings.ReplaceAll(strings.ReplaceAll(rest, "~1", "/"), "~0", "~"), true
}

// render returns the type string of a schema node.
func (t *typer) render(n *yaml.Node, depth int) string {
	n = deref(n)
	switch {
	case n == nil:
		return "any"
	case n.Kind == yaml.ScalarNode:
		if n.Value == "false" {
			return "never"
		}
		return "any"
	case n.Kind != yaml.MappingNode || len(pairs(n)) == 0:
		return "any"
	}

	if ref := field(n, "$ref"); ref != "" {
		s := t.renderRef(n, ref, depth)
		if flag(n, "nullable") {
			s = withNull(s)
		}
		return s
	}

	var s string
	switch {
	case has(n, "enum"):
		s = unionOf(literals(get(n, "enum")))
	case has(n, "const"):
		s = jsonOf(get(n, "const"), false)
	case has(n, "oneOf"):
		s = t.members(n, "oneOf", depth)
	case has(n, "anyOf"):
		s = t.members(n, "anyOf", depth)
	case has(n, "allOf"):
		parts := t.memberList(n, "allOf", depth)
		if has(n, "properties") {
			parts = append(parts, t.objectType(n, depth))
		}
		s = strings.Join(dedupe(parts), " & ")
	default:
		s = t.byType(n, depth)
	}
	if flag(n, "nullable") {
		s = withNull(s)
	}
	return s
}

func (t *typer) memberList(n *yaml.Node, key string, depth int) []string {
	var out []string
	for _, m := range seq(get(n, key)) {
		out = append(out, t.render(m, depth))
	}
	return out
}

func (t *typer) members(n *yaml.Node, key string, depth int) string {
	return strings.Join(dedupe(t.memberList(n, key, depth)), " | ")
}

// renderRef renders a $ref: a component schema by name, any other local
// target by inlining it, and an unresolvable target by its last segment.
func (t *typer) renderRef(n *yaml.Node, ref string, depth int) string {
	if name, ok := schemaName(ref); ok {
		if _, known := t.d.schemaIDs[name]; known {
			t.note(name)
		} else {
			t.d.warn(n, "reference %q names a schema that is not in components.schemas", ref)
		}
		return name
	}
	target, err := pointer(t.d.root, ref)
	if err != nil {
		t.d.warn(n, "%v", err)
		return lastSegment(ref)
	}
	for _, r := range t.stack {
		if r == ref {
			return lastSegment(ref)
		}
	}
	if len(t.stack) >= maxRefHops {
		return lastSegment(ref)
	}
	t.stack = append(t.stack, ref)
	defer func() { t.stack = t.stack[:len(t.stack)-1] }()
	return t.render(target, depth)
}

func lastSegment(ref string) string {
	if i := strings.LastIndexAny(ref, "/#"); i >= 0 && i < len(ref)-1 {
		return ref[i+1:]
	}
	return ref
}

// schemaTypes returns the JSON Schema types of a node: the type keyword (a
// string, or an array in 3.1), or the type its keywords imply.
func schemaTypes(n *yaml.Node) []string {
	tn := get(n, "type")
	switch {
	case tn == nil:
	case tn.Kind == yaml.SequenceNode:
		return strList(tn)
	default:
		if s := str(tn); s != "" {
			return []string{s}
		}
	}
	switch {
	case has(n, "properties") || has(n, "additionalProperties"):
		return []string{"object"}
	case has(n, "items") || has(n, "prefixItems"):
		return []string{"array"}
	}
	return nil
}

func (t *typer) byType(n *yaml.Node, depth int) string {
	types := schemaTypes(n)
	if len(types) == 0 {
		return "any"
	}
	var parts []string
	for _, ty := range types {
		parts = append(parts, t.ofType(n, ty, depth))
	}
	return strings.Join(dedupe(parts), " | ")
}

func (t *typer) ofType(n *yaml.Node, ty string, depth int) string {
	switch ty {
	case "array":
		if pre := seq(get(n, "prefixItems")); len(pre) > 0 {
			var parts []string
			for _, p := range pre {
				parts = append(parts, t.render(p, depth))
			}
			return "[" + strings.Join(parts, ", ") + "]"
		}
		items := get(n, "items")
		if items == nil {
			return "any[]"
		}
		elem := t.render(items, depth)
		if hasTopLevelOperator(elem) {
			elem = "(" + elem + ")"
		}
		return elem + "[]"
	case "object":
		return t.objectType(n, depth)
	case "string", "integer", "number", "boolean":
		if f := field(n, "format"); f != "" {
			return ty + " (" + f + ")"
		}
		return ty
	}
	return ty
}

var identRE = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_$]*$`)

// objectType renders an object schema: inline properties down to
// maxInlineDepth levels, typed additionalProperties as a map, else "object".
func (t *typer) objectType(n *yaml.Node, depth int) string {
	props := pairs(get(n, "properties"))
	if len(props) > 0 {
		if depth >= maxInlineDepth {
			return "object"
		}
		required := map[string]bool{}
		for _, r := range strList(get(n, "required")) {
			required[r] = true
		}
		parts := make([]string, 0, len(props))
		for _, p := range props {
			name := p.key
			if !identRE.MatchString(name) {
				name = quoteJSON(name)
			}
			if !required[p.key] {
				name += "?"
			}
			parts = append(parts, name+": "+t.render(p.value, depth+1))
		}
		return "{ " + strings.Join(parts, ", ") + " }"
	}
	if ap := get(n, "additionalProperties"); ap != nil && ap.Kind == yaml.MappingNode {
		return "map<string, " + t.render(ap, depth) + ">"
	}
	return "object"
}

func withNull(s string) string {
	if s == "null" || strings.HasSuffix(s, " | null") || strings.HasPrefix(s, "null | ") {
		return s
	}
	return s + " | null"
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// literals renders each element of an enum list as a JSON literal.
func literals(n *yaml.Node) []string {
	var out []string
	for _, e := range seq(n) {
		out = append(out, jsonOf(e, false))
	}
	return out
}

func unionOf(parts []string) string {
	if len(parts) == 0 {
		return "any"
	}
	return strings.Join(dedupe(parts), " | ")
}

// hasTopLevelOperator reports whether s has a " | " or " & " outside brackets
// and quotes, so it needs parentheses before "[]".
func hasTopLevelOperator(s string) bool {
	depth := 0
	inString := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case inString:
			if c == '\\' {
				i++
			} else if c == '"' {
				inString = false
			}
		case c == '"':
			inString = true
		case c == '(' || c == '[' || c == '{' || c == '<':
			depth++
		case c == ')' || c == ']' || c == '}' || c == '>':
			depth--
		case depth == 0 && (strings.HasPrefix(s[i:], " | ") || strings.HasPrefix(s[i:], " & ")):
			return true
		}
	}
	return false
}

// constraints returns a Markdown sentence listing the value constraints of a
// schema node ("Constraints: minimum `1`, maximum `200`."), or "".
func constraints(n *yaml.Node) string {
	n = deref(n)
	if !isMapping(n) {
		return ""
	}
	var parts []string
	add := func(label, value string) { parts = append(parts, label+" `"+value+"`") }
	lit := func(key string) string {
		if v := get(n, key); v != nil && v.Kind == yaml.ScalarNode {
			return jsonOf(v, false)
		}
		return ""
	}
	// 3.0 uses booleans on minimum and maximum, 3.1 separate numbers.
	for _, k := range []struct{ key, excl, label, exclLabel string }{
		{"minimum", "exclusiveMinimum", "minimum", "exclusive minimum"},
		{"maximum", "exclusiveMaximum", "maximum", "exclusive maximum"},
	} {
		v, e := lit(k.key), get(n, k.excl)
		switch {
		case v != "" && flag(n, k.excl):
			add(k.exclLabel, v)
		case v != "":
			add(k.label, v)
		}
		if e != nil && e.Kind == yaml.ScalarNode && e.ShortTag() != "!!bool" {
			add(k.exclLabel, jsonOf(e, false))
		}
	}
	if v := lit("multipleOf"); v != "" {
		add("multiple of", v)
	}
	for _, k := range []struct{ key, label string }{
		{"minLength", "minimum length"}, {"maxLength", "maximum length"},
	} {
		if v := lit(k.key); v != "" {
			add(k.label, v)
		}
	}
	if p := field(n, "pattern"); p != "" {
		add("pattern", p)
	}
	for _, k := range []struct{ key, label string }{
		{"minItems", "minimum items"}, {"maxItems", "maximum items"},
		{"minProperties", "minimum properties"}, {"maxProperties", "maximum properties"},
	} {
		if v := lit(k.key); v != "" {
			add(k.label, v)
		}
	}
	if flag(n, "uniqueItems") {
		parts = append(parts, "unique items")
	}
	if len(parts) == 0 {
		return ""
	}
	return fmt.Sprintf("Constraints: %s.", strings.Join(parts, ", "))
}
