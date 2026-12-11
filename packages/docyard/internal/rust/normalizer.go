package rust

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

// NormalizeOptions supplies what the normalizer cannot learn from the rustdoc
// JSON alone. The zero value is valid.
type NormalizeOptions struct {
	// ReadSource returns the text of a source file named as in rustdoc spans.
	// With it, the initializers of constants and statics that rustdoc leaves
	// out are read from the source, and out-of-line modules are ordered by
	// the line of their "mod name;" declaration.
	ReadSource func(file string) ([]byte, bool)
	// ProjectPath maps a span's file name to the path stored in Source.File
	// and Diagnostic.File; "" drops the location. Nil keeps the name.
	ProjectPath func(file string) string
}

// Result is a normalized crate.
type Result struct {
	// Root is the id of the root item, the crate.
	Root string
	// Items is the whole tree, parents first, siblings in source order.
	Items []schema.Item
	// Diagnostics lists what was left out, in the order it was met.
	Diagnostics []schema.Diagnostic
}

// Normalize converts rustdoc JSON into schema items.
//
// The tree is built from the module graph the crate exports. Every item has
// one canonical place: where it is defined when that module is public, and
// otherwise the first public re-export. The other public paths to it become
// alias entries. Members come from the item's own fields, variants, trait
// items, and inherent impl blocks; trait implementations become bases.
func Normalize(doc *RustdocFile, opts NormalizeOptions) (*Result, error) {
	if doc == nil || doc.byID == nil {
		return nil, fmt.Errorf("rustdoc JSON was not parsed with ParseRustdoc")
	}
	n := &normalizer{
		doc:      doc,
		opts:     opts,
		nodes:    map[int]*node{},
		byID:     map[string]*node{},
		srcCache: map[string][]string{},
		aliased:  map[aliasKey]bool{},
	}
	root := doc.item(doc.Root)
	if root.kind != "module" {
		return nil, fmt.Errorf("rustdoc JSON: the root item is a %s, not a module", root.kind)
	}
	n.root = n.place(root, nil, root.Name, position{}, 0, nil)
	n.placeReexports()
	n.assignIDs()
	res := &Result{Root: n.root.id}
	n.emit(n.root, 0, &res.Items)
	res.Diagnostics = n.diags
	return res, nil
}

// position orders siblings by where they are declared.
type position struct {
	file      string
	line, col int
	seq       int
}

func (p position) less(q position) bool {
	if p.file != q.file {
		return p.file < q.file
	}
	if p.line != q.line {
		return p.line < q.line
	}
	if p.col != q.col {
		return p.col < q.col
	}
	return p.seq < q.seq
}

// node is one place in the output tree: a canonical item or an alias entry.
type node struct {
	item     *rdItem
	name     string
	kind     string // schema kind
	parent   *node
	children []*node
	alias    *node   // set on an alias entry: the canonical node
	use      *rdItem // the use declaration of an alias or a re-export claim
	pos      position
	group    int     // 0 fields, variants, and trait items; 1 members of impls
	via      *rdItem // the trait impl a member comes from, nil for inherent members
	impls    []*rdItem
	depth    int
	id       string
}

type aliasKey struct {
	module *node
	target int
}

type normalizer struct {
	doc      *RustdocFile
	opts     NormalizeOptions
	root     *node
	nodes    map[int]*node    // canonical node of each rustdoc item
	byID     map[string]*node // every node by its output id
	modules  []*node          // module nodes whose re-exports are still to be placed
	aliased  map[aliasKey]bool
	diags    []schema.Diagnostic
	srcCache map[string][]string
	seq      int
}

func (n *normalizer) diag(level, file string, line int, format string, args ...any) {
	d := schema.Diagnostic{Level: level, Message: fmt.Sprintf(format, args...)}
	if file != "" && n.opts.ProjectPath != nil {
		file = n.opts.ProjectPath(file)
	}
	d.File, d.Line = file, line
	n.diags = append(n.diags, d)
}

// documentedKind reports whether items of the rustdoc kind appear in the
// output at module level.
func documentedKind(kind string) bool {
	switch kind {
	case "module", "struct", "union", "enum", "trait", "type_alias", "function",
		"constant", "static", "macro", "proc_macro":
		return true
	}
	return false
}

// schemaKind maps a rustdoc kind to a schema kind; parent is nil for the root.
func schemaKind(it *rdItem, parent *node) string {
	switch it.kind {
	case "module":
		return schema.KindModule
	case "struct", "union":
		return schema.KindStruct
	case "enum":
		return schema.KindEnum
	case "trait":
		return schema.KindTrait
	case "type_alias", "assoc_type":
		return schema.KindTypeAlias
	case "function":
		if parent == nil || parent.item.kind == "module" {
			return schema.KindFunction
		}
		return schema.KindMethod
	case "constant", "assoc_const":
		return schema.KindConstant
	case "static":
		return schema.KindVariable
	case "macro", "proc_macro":
		return schema.KindMacro
	case "struct_field":
		return schema.KindField
	case "variant":
		return schema.KindVariant
	}
	return ""
}

func spanPosition(it *rdItem, seq int) position {
	p := position{seq: seq}
	if it.Span != nil {
		p.file, p.line, p.col = it.Span.Filename, it.Span.Begin[0], it.Span.Begin[1]
	}
	return p
}

// place creates the node of an item and, below it, the nodes of everything the
// item contains.
func (n *normalizer) place(it *rdItem, parent *node, name string, pos position, group int, via *rdItem) *node {
	nd := &node{
		item: it, name: name, parent: parent, kind: schemaKind(it, parent),
		pos: pos, group: group, via: via,
	}
	if parent != nil {
		nd.depth = parent.depth + 1
		parent.children = append(parent.children, nd)
	}
	n.nodes[it.ID] = nd

	switch it.kind {
	case "module":
		n.modules = append(n.modules, nd)
		var m rdModule
		if it.decode(&m) != nil {
			return nd
		}
		for _, id := range m.Items {
			child := n.doc.item(id)
			if child == nil || child.kind == "use" {
				continue
			}
			if child.CrateID != 0 || child.hidden() || !child.isPublic() {
				continue
			}
			if !documentedKind(child.kind) {
				if child.kind != "impl" {
					n.diag(schema.LevelInfo, spanFile(child), spanLine(child),
						"%s %q is not documented: Docyard does not support rustdoc items of kind %s", child.kind, child.Name, child.kind)
				}
				continue
			}
			n.place(child, nd, child.Name, n.modulePosition(nd, child), 0, nil)
		}
	case "struct":
		var s rdStruct
		if it.decode(&s) != nil {
			return nd
		}
		n.placeFields(nd, s.Kind.Fields, true)
		n.placeImpls(nd, s.Impls)
	case "union":
		var u rdUnion
		if it.decode(&u) != nil {
			return nd
		}
		n.placeFields(nd, u.Fields, true)
		n.placeImpls(nd, u.Impls)
	case "enum":
		var e rdEnum
		if it.decode(&e) != nil {
			return nd
		}
		for _, id := range e.Variants {
			if v := n.doc.item(id); v != nil && v.kind == "variant" && !v.hidden() {
				n.place(v, nd, v.Name, spanPosition(v, n.next()), 0, nil)
			}
		}
		n.placeImpls(nd, e.Impls)
	case "variant":
		var v rdVariant
		if it.decode(&v) != nil {
			return nd
		}
		n.placeFields(nd, v.Kind.Fields, false)
	case "trait":
		var t rdTrait
		if it.decode(&t) != nil {
			return nd
		}
		for _, id := range t.Items {
			m := n.doc.item(id)
			if m == nil || m.hidden() {
				continue
			}
			switch m.kind {
			case "function", "assoc_const", "assoc_type":
				n.place(m, nd, m.Name, spanPosition(m, n.next()), 0, nil)
			}
		}
	}
	return nd
}

func spanFile(it *rdItem) string {
	if it.Span == nil {
		return ""
	}
	return it.Span.Filename
}

func spanLine(it *rdItem) int {
	if it.Span == nil {
		return 0
	}
	return it.Span.Begin[0]
}

func (n *normalizer) next() int {
	n.seq++
	return n.seq
}

// modulePosition places a child of a module. A module declared out of line has
// the span of its own file, so its position comes from its "mod name;" line in
// the parent's file when the source is readable and from the front of the
// parent otherwise.
func (n *normalizer) modulePosition(parent *node, child *rdItem) position {
	pos := spanPosition(child, n.next())
	parentFile := spanFile(parent.item)
	if child.kind == "module" && parentFile != "" && pos.file != parentFile {
		pos.file, pos.line, pos.col = parentFile, 0, 0
		if line, ok := n.declaredAt(parentFile, child.Name); ok {
			pos.line, pos.col = line, 1
		}
	}
	return pos
}

func (n *normalizer) placeFields(parent *node, ids []int, requirePublic bool) {
	for _, id := range ids {
		f := n.doc.item(id)
		if f == nil || f.kind != "struct_field" || f.hidden() {
			continue
		}
		if requirePublic && !f.isPublic() {
			continue
		}
		n.place(f, parent, f.Name, spanPosition(f, n.next()), 0, nil)
	}
}

// placeImpls creates the members of the inherent impl blocks of a type, the
// documented members of its trait impls, and records the impls for its bases.
func (n *normalizer) placeImpls(parent *node, ids []int) {
	for _, id := range ids {
		im := n.doc.item(id)
		if im == nil || im.kind != "impl" {
			continue
		}
		var impl rdImpl
		if im.decode(&impl) != nil || impl.IsSynthetic || impl.IsNegative || impl.BlanketImpl != nil {
			continue
		}
		parent.impls = append(parent.impls, im)
		for _, mid := range impl.Items {
			m := n.doc.item(mid)
			if m == nil || m.hidden() {
				continue
			}
			if m.kind != "function" && m.kind != "assoc_const" {
				continue
			}
			var via *rdItem
			if impl.Trait == nil {
				if !m.isPublic() {
					continue
				}
			} else {
				// Trait implementations are documented on the trait; only a
				// member that carries its own text earns an entry here.
				if strings.TrimSpace(m.Docs) == "" {
					continue
				}
				via = im
			}
			n.place(m, parent, m.Name, spanPosition(m, n.next()), 1, via)
		}
	}
}

// placeReexports adds the public use declarations of every module, shallowest
// module first, so the first public path to an item that has no public home is
// also the shortest.
func (n *normalizer) placeReexports() {
	done := map[*node]bool{}
	for {
		var next *node
		for _, m := range n.modules {
			if !done[m] && (next == nil || m.depth < next.depth) {
				next = m
			}
		}
		if next == nil {
			return
		}
		done[next] = true
		n.placeModuleReexports(next)
	}
}

type export struct {
	name   string
	target int
	use    *rdItem
}

func (n *normalizer) placeModuleReexports(m *node) {
	var mod rdModule
	if m.item.decode(&mod) != nil {
		return
	}
	var uses []*rdItem
	for _, id := range mod.Items {
		if it := n.doc.item(id); it != nil && it.kind == "use" && it.isPublic() {
			uses = append(uses, it)
		}
	}
	sort.SliceStable(uses, func(i, j int) bool { return spanPosition(uses[i], 0).less(spanPosition(uses[j], 0)) })

	for _, u := range uses {
		for _, e := range n.expandUse(u, u, 0) {
			t := n.doc.item(e.target)
			if t == nil || t.CrateID != 0 {
				n.diag(schema.LevelInfo, spanFile(u), spanLine(u),
					"the re-export of %s is not documented: it is not part of this crate", e.name)
				continue
			}
			if t.hidden() || !documentedKind(t.kind) {
				continue
			}
			pos := spanPosition(u, n.next())
			if canon := n.nodes[e.target]; canon != nil {
				key := aliasKey{m, e.target}
				if (canon.parent == m && canon.name == e.name) || n.aliased[key] {
					continue
				}
				n.aliased[key] = true
				m.children = append(m.children, &node{
					item: t, name: e.name, kind: canon.kind, parent: m, alias: canon, use: e.use,
					pos: pos, depth: m.depth + 1,
				})
				continue
			}
			claimed := n.place(t, m, e.name, pos, 0, nil)
			claimed.use = e.use
		}
	}
}

// expandUse lists what a use declaration makes public: one export, or for a
// glob of a module one per public item of that module.
func (n *normalizer) expandUse(u, origin *rdItem, depth int) []export {
	var decl rdUse
	if u.decode(&decl) != nil {
		return nil
	}
	if decl.ID == nil {
		n.diag(schema.LevelInfo, spanFile(origin), spanLine(origin), "the re-export of %s is not documented: it does not resolve to an item", decl.Source)
		return nil
	}
	if !decl.IsGlob {
		return []export{{name: decl.Name, target: *decl.ID, use: origin}}
	}
	t := n.doc.item(*decl.ID)
	if t == nil || t.CrateID != 0 {
		n.diag(schema.LevelInfo, spanFile(origin), spanLine(origin), "the glob re-export of %s is not documented: it is not part of this crate", decl.Source)
		return nil
	}
	if t.kind != "module" || depth > 8 {
		n.diag(schema.LevelWarning, spanFile(origin), spanLine(origin), "the glob re-export of %s is not documented: only globs of modules are", decl.Source)
		return nil
	}
	var mod rdModule
	if t.decode(&mod) != nil {
		return nil
	}
	var out []export
	for _, id := range mod.Items {
		it := n.doc.item(id)
		if it == nil || !it.isPublic() {
			continue
		}
		if it.kind == "use" {
			out = append(out, n.expandUse(it, origin, depth+1)...)
			continue
		}
		out = append(out, export{name: it.Name, target: it.ID, use: origin})
	}
	return out
}

// assignIDs allocates every id, parents first and siblings in source order, so
// the first of two same-named siblings keeps the plain id.
func (n *normalizer) assignIDs() {
	alloc := schema.NewIDAllocator()
	var walk func(nd *node, parentID string)
	walk = func(nd *node, parentID string) {
		nd.id = alloc.Child(parentID, nd.name, nd.kind)
		n.byID[nd.id] = nd
		sort.SliceStable(nd.children, func(i, j int) bool {
			a, b := nd.children[i], nd.children[j]
			if a.group != b.group {
				return a.group < b.group
			}
			return a.pos.less(b.pos)
		})
		for _, c := range nd.children {
			walk(c, nd.id)
		}
	}
	walk(n.root, "")
}

// emit appends the item of nd and then those of its children.
func (n *normalizer) emit(nd *node, order int, out *[]schema.Item) {
	*out = append(*out, n.build(nd, order))
	for i, c := range nd.children {
		n.emit(c, i, out)
	}
}

// refTarget returns what a name that stands for a rustdoc item should link to,
// as "id:<id>" for a documented item, "url:<url>" for one documented
// elsewhere, and "" when there is no page for it.
func (n *normalizer) refTarget(id int) string {
	if nd := n.nodes[id]; nd != nil {
		return "id:" + nd.id
	}
	if u := n.externalURL(id); u != "" {
		return "url:" + u
	}
	return ""
}

// externalURL builds the documentation URL of an item of another crate from
// the crate's html_root_url (docs.rs when it has none).
func (n *normalizer) externalURL(id int) string {
	p, ok := n.doc.Paths[strconv.Itoa(id)]
	if !ok || p.CrateID == 0 || len(p.Path) < 2 {
		return ""
	}
	crate := n.doc.ExternalCrates[strconv.Itoa(p.CrateID)]
	base := strings.TrimRight(crate.HTMLRootURL, "/")
	if base == "" {
		base = "https://docs.rs/" + p.Path[0] + "/latest"
	}
	dirs, name := p.Path[:len(p.Path)-1], p.Path[len(p.Path)-1]
	prefix := map[string]string{
		"struct": "struct", "enum": "enum", "trait": "trait", "type_alias": "type",
		"function": "fn", "macro": "macro", "constant": "constant", "union": "union",
		"static": "static", "primitive": "primitive",
	}
	switch p.Kind {
	case "module":
		return base + "/" + strings.Join(p.Path, "/") + "/index.html"
	case "variant":
		if len(dirs) < 2 {
			return ""
		}
		parent := dirs[len(dirs)-1]
		return base + "/" + strings.Join(dirs[:len(dirs)-1], "/") + "/enum." + parent + ".html#variant." + name
	}
	pre, ok := prefix[p.Kind]
	if !ok {
		return ""
	}
	return base + "/" + strings.Join(dirs, "/") + "/" + pre + "." + name + ".html"
}

// linkResolver returns the resolver of one item's intra-doc links.
func (n *normalizer) linkResolver(it *rdItem) linkResolver {
	return func(key string) (string, bool) {
		id, ok := it.Links[key]
		if !ok {
			return "", false
		}
		switch t := n.refTarget(id); {
		case strings.HasPrefix(t, "id:"):
			return "docyard:" + strings.TrimPrefix(t, "id:"), true
		case strings.HasPrefix(t, "url:"):
			return strings.TrimPrefix(t, "url:"), true
		}
		return "", true
	}
}
