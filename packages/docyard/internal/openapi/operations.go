package openapi

import (
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

// httpMethods are the operation keys of a path item.
var httpMethods = []string{"get", "put", "post", "delete", "options", "head", "patch", "trace"}

// operation is an operation found in the spec, with its id already allocated
// so that other items can link to it before it is built.
type operation struct {
	id       string
	parent   string
	method   string // lower case
	route    string
	webhook  bool
	op       *yaml.Node
	pathItem *yaml.Node
	keyLine  int
	tags     []string
}

// collectOperations lists the operations of paths (or of webhooks) in source
// order, path by path and method by method as written.
func (d *doc) collectOperations(paths *yaml.Node, webhook bool) []operation {
	var out []operation
	for _, p := range pairs(paths) {
		if strings.HasPrefix(p.key, "x-") {
			continue
		}
		item := d.follow(p.value)
		if item == nil {
			continue
		}
		for _, m := range pairs(item) {
			if !slices.Contains(httpMethods, m.key) || !isMapping(m.value) {
				continue
			}
			route := p.key
			if webhook {
				route = "/" + strings.TrimPrefix(p.key, "/")
			}
			out = append(out, operation{
				method: m.key, route: route, webhook: webhook,
				op: deref(m.value), pathItem: item, keyLine: m.keyN.Line,
				tags: strList(get(m.value, "tags")),
			})
		}
	}
	return out
}

// operationName is the item name: the operationId, else the method and path.
func (o operation) name() string {
	if id := field(o.op, "operationId"); id != "" {
		return id
	}
	return o.method + "_" + sanitizePath(o.route)
}

// operationItem builds the item of an operation.
func (d *doc) operationItem(o operation) schema.Item {
	t := d.newTyper()
	method := strings.ToUpper(o.method)

	h := &schema.HTTP{
		Method:      method,
		Route:       o.route,
		OperationID: field(o.op, "operationId"),
		Tags:        o.tags,
	}
	params := d.parameters(o, t)
	if body := d.follow(get(o.op, "requestBody")); body != nil {
		h.Request = &schema.Request{
			Description: schema.CleanMarkdown(text(get(o.op, "requestBody"), body, "description")),
			Required:    flag(body, "required"),
			Content:     d.contents(get(body, "content"), t),
		}
	}
	h.Responses = d.responses(get(o.op, "responses"), t)
	h.Security = d.effectiveSecurity(o.op)
	if srv := d.serversOf(o.op); srv != nil {
		h.Servers = srv
	} else if srv := d.serversOf(o.pathItem); srv != nil {
		h.Servers = srv
	}

	dep, description := d.deprecation(flag(o.op, "deprecated"), field(o.op, "description"))
	summary, description := splitDoc(field(o.op, "summary"), description)

	it := schema.Item{
		ID:          o.id,
		Kind:        schema.KindOperation,
		Subkind:     o.method,
		Signature:   method + " " + o.route,
		Summary:     summary,
		Description: description,
		Params:      params,
		Returns:     primaryResponse(h.Responses),
		Deprecated:  dep,
		See:         seeLinks(o.op),
		Refs:        t.refs(),
		HTTP:        h,
		Source:      d.source(o.keyLine),
	}
	return it
}

// primaryResponse is the first success (2xx) response in spec order.
func primaryResponse(responses []schema.Response) *schema.Returns {
	for _, r := range responses {
		if !strings.HasPrefix(r.Status, "2") {
			continue
		}
		ret := &schema.Returns{Doc: r.Description}
		if len(r.Content) > 0 {
			ret.Type = r.Content[0].Type
		}
		if ret.Type == "" && ret.Doc == "" {
			return nil
		}
		return ret
	}
	return nil
}

// parameters merges the parameters of the path item and the operation: the
// path item's first, an operation parameter replacing a path-level one with
// the same name and location.
func (d *doc) parameters(o operation, t *typer) []schema.Param {
	type entry struct {
		name, in string
		n        *yaml.Node
		origin   *yaml.Node
	}
	var list []entry
	add := func(params *yaml.Node) {
		for _, raw := range seq(get(params, "parameters")) {
			p := d.follow(raw)
			if p == nil {
				continue
			}
			e := entry{name: field(p, "name"), in: field(p, "in"), n: p, origin: raw}
			if e.name == "" || !slices.Contains(schema.ParamLocations, e.in) {
				d.warn(raw, "a parameter needs a name and an in of path, query, header, or cookie; skipped")
				continue
			}
			replaced := false
			for i := range list {
				if list[i].name == e.name && list[i].in == e.in {
					list[i], replaced = e, true
				}
			}
			if !replaced {
				list = append(list, e)
			}
		}
	}
	add(o.pathItem)
	add(o.op)

	var out []schema.Param
	names := map[string]bool{}
	for _, e := range list {
		if names[e.name] {
			d.warn(e.n, "parameter %q is declared in two locations; only the first is listed", e.name)
			continue
		}
		names[e.name] = true
		out = append(out, d.param(e.name, e.in, e.n, e.origin, t))
	}
	return out
}

// param builds one parameter or response header from its definition.
func (d *doc) param(name, in string, p, origin *yaml.Node, t *typer) schema.Param {
	sch := get(p, "schema")
	if sch == nil {
		// A parameter may carry its schema in a single content entry instead.
		if cs := pairs(get(p, "content")); len(cs) > 0 {
			sch = get(cs[0].value, "schema")
		}
	}
	required := flag(p, "required") || in == "path"
	out := schema.Param{Name: name, Kind: "keyword-only", In: in, Optional: !required}
	if sch != nil {
		out.Type = t.render(sch, 0)
		if !required {
			out.Default = defaultOf(sch)
		}
	}
	parts := []string{schema.CleanMarkdown(text(origin, p, "description"))}
	if flag(p, "deprecated") {
		parts = append(parts, "Deprecated.")
	}
	parts = append(parts, constraints(sch))
	if ex, ok := getPair(p, "example"); ok {
		parts = append(parts, "Example: `"+jsonOf(ex.value, false)+"`.")
	} else if ex, ok := getPair(sch, "example"); ok {
		parts = append(parts, "Example: `"+jsonOf(ex.value, false)+"`.")
	}
	out.Doc = joinParagraphs(parts...)
	return out
}

// contents lists the media types of a content map in source order.
func (d *doc) contents(content *yaml.Node, t *typer) []schema.Content {
	var out []schema.Content
	for _, p := range pairs(content) {
		c := schema.Content{MediaType: p.key}
		sch := get(p.value, "schema")
		if sch != nil {
			c.Type = t.render(sch, 0)
		}
		c.Examples = d.examplesOf(p.value, p.key)
		if len(c.Examples) == 0 && isMapping(sch) && !has(sch, "$ref") {
			c.Examples = d.examplesOf(sch, p.key)
		}
		out = append(out, c)
	}
	return out
}

// responses lists every response in source order, "default" last.
func (d *doc) responses(responses *yaml.Node, t *typer) []schema.Response {
	var out []schema.Response
	var def *schema.Response
	for _, p := range pairs(responses) {
		if strings.HasPrefix(p.key, "x-") {
			continue
		}
		r := d.follow(p.value)
		if r == nil {
			continue
		}
		resp := schema.Response{
			Status:      p.key,
			Description: schema.CleanMarkdown(text(p.value, r, "description")),
			Content:     d.contents(get(r, "content"), t),
		}
		for _, h := range pairs(get(r, "headers")) {
			hd := d.follow(h.value)
			if hd == nil {
				continue
			}
			resp.Headers = append(resp.Headers, d.param(h.key, "header", hd, h.value, t))
		}
		if p.key == "default" {
			def = &resp
			continue
		}
		out = append(out, resp)
	}
	if def != nil {
		out = append(out, *def)
	}
	return out
}

// effectiveSecurity returns the alternatives that authorize the operation: its
// own security, which replaces the file's, else the file's.
func (d *doc) effectiveSecurity(op *yaml.Node) []schema.SecurityRequirement {
	n := get(op, "security")
	if !has(op, "security") {
		n = get(d.root, "security")
	}
	var out []schema.SecurityRequirement
	anyScheme := false
	for _, req := range seq(n) {
		r := schema.SecurityRequirement{Schemes: []schema.SecurityUse{}}
		for _, p := range pairs(req) {
			if !d.securityNames[p.key] {
				d.warn(p.keyN, "security requirement names %q, which is not in components.securitySchemes; skipped", p.key)
				continue
			}
			r.Schemes = append(r.Schemes, schema.SecurityUse{Name: p.key, Scopes: strList(p.value)})
		}
		if len(pairs(req)) > 0 && len(r.Schemes) == 0 {
			continue
		}
		anyScheme = anyScheme || len(r.Schemes) > 0
		out = append(out, r)
	}
	if !anyScheme {
		return nil
	}
	return out
}
