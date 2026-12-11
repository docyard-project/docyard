package openapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// The extractor reads the spec as a yaml.Node tree, never as Go maps, so that
// every mapping is walked in document order and the output is byte-stable. YAML
// and JSON specs share this path (JSON is a subset of YAML).

// pair is one entry of a mapping node.
type pair struct {
	key   string
	keyN  *yaml.Node
	value *yaml.Node
}

// deref follows YAML aliases.
func deref(n *yaml.Node) *yaml.Node {
	for hops := 0; n != nil && n.Kind == yaml.AliasNode && hops < 32; hops++ {
		n = n.Alias
	}
	return n
}

func isMapping(n *yaml.Node) bool { n = deref(n); return n != nil && n.Kind == yaml.MappingNode }
func isSeq(n *yaml.Node) bool     { n = deref(n); return n != nil && n.Kind == yaml.SequenceNode }

// pairs lists the entries of a mapping in document order. A YAML merge key
// ("<<") contributes the merged mapping's entries after the node's own.
func pairs(n *yaml.Node) []pair {
	n = deref(n)
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	var out []pair
	seen := map[string]bool{}
	var merged []*yaml.Node
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := deref(n.Content[i]), n.Content[i+1]
		if k.Kind != yaml.ScalarNode {
			continue
		}
		if k.ShortTag() == "!!merge" {
			if dv := deref(v); dv != nil {
				switch dv.Kind {
				case yaml.MappingNode:
					merged = append(merged, dv)
				case yaml.SequenceNode:
					merged = append(merged, dv.Content...)
				}
			}
			continue
		}
		if seen[k.Value] {
			continue
		}
		seen[k.Value] = true
		out = append(out, pair{key: k.Value, keyN: k, value: v})
	}
	for _, m := range merged {
		for _, p := range pairs(m) {
			if !seen[p.key] {
				seen[p.key] = true
				out = append(out, p)
			}
		}
	}
	return out
}

// get returns the value of key in a mapping, or nil.
func get(n *yaml.Node, key string) *yaml.Node {
	for _, p := range pairs(n) {
		if p.key == key {
			return deref(p.value)
		}
	}
	return nil
}

// getPair is get that also returns the key node (for line numbers).
func getPair(n *yaml.Node, key string) (pair, bool) {
	for _, p := range pairs(n) {
		if p.key == key {
			return p, true
		}
	}
	return pair{}, false
}

// str returns the text of a scalar node, "" for anything else (null included).
func str(n *yaml.Node) string {
	n = deref(n)
	if n == nil || n.Kind != yaml.ScalarNode || n.ShortTag() == "!!null" {
		return ""
	}
	return n.Value
}

// field is str(get(n, key)).
func field(n *yaml.Node, key string) string { return str(get(n, key)) }

// flag reports whether key is the boolean true.
func flag(n *yaml.Node, key string) bool {
	v := get(n, key)
	return v != nil && v.Kind == yaml.ScalarNode && v.ShortTag() == "!!bool" && v.Value == "true"
}

// has reports whether the mapping has key at all.
func has(n *yaml.Node, key string) bool { _, ok := getPair(n, key); return ok }

// seq returns the elements of a sequence node.
func seq(n *yaml.Node) []*yaml.Node {
	n = deref(n)
	if n == nil || n.Kind != yaml.SequenceNode {
		return nil
	}
	return n.Content
}

// strList returns the scalar elements of a sequence node.
func strList(n *yaml.Node) []string {
	var out []string
	for _, e := range seq(n) {
		if s := str(e); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// pointer resolves a local JSON pointer ("#/components/schemas/Pet") against
// root.
func pointer(root *yaml.Node, ref string) (*yaml.Node, error) {
	frag, ok := strings.CutPrefix(ref, "#")
	if !ok {
		return nil, fmt.Errorf("reference %q points outside this file; only local references are followed", ref)
	}
	cur := deref(root)
	if frag == "" {
		return cur, nil
	}
	if !strings.HasPrefix(frag, "/") {
		return nil, fmt.Errorf("reference %q is not a JSON pointer", ref)
	}
	for _, seg := range strings.Split(frag[1:], "/") {
		if dec, err := url.PathUnescape(seg); err == nil {
			seg = dec
		}
		seg = strings.ReplaceAll(strings.ReplaceAll(seg, "~1", "/"), "~0", "~")
		switch {
		case isMapping(cur):
			next := get(cur, seg)
			if next == nil {
				return nil, fmt.Errorf("reference %q: nothing named %q", ref, seg)
			}
			cur = next
		case isSeq(cur):
			i, err := strconv.Atoi(seg)
			items := seq(cur)
			if err != nil || i < 0 || i >= len(items) {
				return nil, fmt.Errorf("reference %q: no element %q", ref, seg)
			}
			cur = deref(items[i])
		default:
			return nil, fmt.Errorf("reference %q: %q is not inside an object", ref, seg)
		}
	}
	return cur, nil
}

func quoteJSON(s string) string {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	return strings.TrimSuffix(b.String(), "\n")
}

// jsonScalar renders a scalar node as a JSON literal.
func jsonScalar(n *yaml.Node) string {
	switch n.ShortTag() {
	case "!!null":
		return "null"
	case "!!bool":
		if n.Value == "true" || n.Value == "false" {
			return n.Value
		}
	case "!!int":
		if json.Valid([]byte(n.Value)) {
			return n.Value
		}
		if v, err := strconv.ParseInt(strings.ReplaceAll(n.Value, "_", ""), 0, 64); err == nil {
			return strconv.FormatInt(v, 10)
		}
	case "!!float":
		if json.Valid([]byte(n.Value)) {
			return n.Value
		}
		if v, err := strconv.ParseFloat(strings.ReplaceAll(n.Value, "_", ""), 64); err == nil && v-v == 0 {
			return strconv.FormatFloat(v, 'g', -1, 64)
		}
	}
	return quoteJSON(n.Value)
}

// jsonOf renders a node as JSON with keys in document order: compact when
// indent is false, two-space indented otherwise.
func jsonOf(n *yaml.Node, indent bool) string {
	var b strings.Builder
	writeJSON(&b, n, indent, 0)
	return b.String()
}

func writeJSON(b *strings.Builder, n *yaml.Node, indent bool, level int) {
	n = deref(n)
	nl := func(l int) {
		if indent {
			b.WriteByte('\n')
			b.WriteString(strings.Repeat("  ", l))
		}
	}
	switch {
	case n == nil:
		b.WriteString("null")
	case n.Kind == yaml.MappingNode:
		ps := pairs(n)
		if len(ps) == 0 {
			b.WriteString("{}")
			return
		}
		b.WriteByte('{')
		for i, p := range ps {
			if i > 0 {
				b.WriteByte(',')
			}
			nl(level + 1)
			b.WriteString(quoteJSON(p.key))
			b.WriteByte(':')
			if indent {
				b.WriteByte(' ')
			}
			writeJSON(b, p.value, indent, level+1)
		}
		nl(level)
		b.WriteByte('}')
	case n.Kind == yaml.SequenceNode:
		if len(n.Content) == 0 {
			b.WriteString("[]")
			return
		}
		b.WriteByte('[')
		for i, e := range n.Content {
			if i > 0 {
				b.WriteByte(',')
			}
			nl(level + 1)
			writeJSON(b, e, indent, level+1)
		}
		nl(level)
		b.WriteByte(']')
	case n.Kind == yaml.ScalarNode:
		b.WriteString(jsonScalar(n))
	default:
		b.WriteString("null")
	}
}

// parseJSON reads JSON into the same node tree the YAML parser yields, with
// object keys in document order and line numbers. It exists because JSON
// allows escapes ("\/") that the YAML parser rejects.
func parseJSON(raw []byte) (*yaml.Node, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	lineAt := func(offset int64) int {
		if offset > int64(len(raw)) {
			offset = int64(len(raw))
		}
		return 1 + bytes.Count(raw[:offset], []byte("\n"))
	}
	var value func() (*yaml.Node, error)
	value = func() (*yaml.Node, error) {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		line := lineAt(dec.InputOffset())
		switch v := tok.(type) {
		case json.Delim:
			if v == '{' {
				obj := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Line: line}
				for dec.More() {
					kt, err := dec.Token()
					if err != nil {
						return nil, err
					}
					key, ok := kt.(string)
					if !ok {
						return nil, fmt.Errorf("object key is not a string")
					}
					keyNode := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key, Line: lineAt(dec.InputOffset())}
					val, err := value()
					if err != nil {
						return nil, err
					}
					obj.Content = append(obj.Content, keyNode, val)
				}
				_, err := dec.Token() // the closing brace
				return obj, err
			}
			arr := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq", Line: line}
			for dec.More() {
				el, err := value()
				if err != nil {
					return nil, err
				}
				arr.Content = append(arr.Content, el)
			}
			_, err := dec.Token() // the closing bracket
			return arr, err
		case string:
			return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: v, Line: line}, nil
		case json.Number:
			tag := "!!int"
			if strings.ContainsAny(v.String(), ".eE") {
				tag = "!!float"
			}
			return &yaml.Node{Kind: yaml.ScalarNode, Tag: tag, Value: v.String(), Line: line}, nil
		case bool:
			return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: strconv.FormatBool(v), Line: line}, nil
		default:
			return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null", Value: "null", Line: line}, nil
		}
	}
	n, err := value()
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, fmt.Errorf("unexpected data after the top-level value")
	}
	return n, nil
}
