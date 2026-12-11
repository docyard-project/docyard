package openapi_test

import (
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

func widgets(t *testing.T) (*schema.File, map[string]schema.Item) {
	t.Helper()
	return extract(t, "widgets", widgetsSpec)
}

func TestWidgetsFileMetadata(t *testing.T) {
	f, byID := widgets(t)
	eq(t, "title", f.Title, "Widgets API")
	eq(t, "version", f.Version, "1.2.0")
	eq(t, "spec version", f.Generator.ToolVersion, "3.0.3")
	eq(t, "spec name", f.Spec, "widgets.openapi.yaml")

	// Server variables are filled with their defaults so that the URL is callable.
	if len(f.Servers) != 3 {
		t.Fatalf("servers: %+v", f.Servers)
	}
	eq(t, "server 0", f.Servers[0].URL, "https://api.example.com/v1")
	if !strings.Contains(f.Servers[0].Description, "`v1` (default), `v2`") {
		t.Errorf("server 0 description does not list the allowed values: %q", f.Servers[0].Description)
	}
	eq(t, "server 1", f.Servers[1].URL, "https://staging.example.com/v1")
	eq(t, "server 2", f.Servers[2].URL, "http://localhost:8080")

	var names []string
	for _, s := range f.SecuritySchemes {
		names = append(names, s.Name+":"+s.Type)
	}
	eqList(t, "security schemes", names, []string{"ApiKeyAuth:apiKey", "BearerAuth:http", "OAuth2:oauth2"})
	key := f.SecuritySchemes[0]
	eq(t, "api key location", key.In, "header")
	eq(t, "api key name", key.Parameter, "X-Api-Key")
	bearer := f.SecuritySchemes[1]
	eq(t, "bearer scheme", bearer.Scheme, "bearer")
	eq(t, "bearer format", bearer.BearerFormat, "JWT")
	flow := f.SecuritySchemes[2].Flows[0]
	eq(t, "flow type", flow.Type, "authorizationCode")
	eq(t, "token url", flow.TokenURL, "https://auth.example.com/token")
	if len(flow.Scopes) != 2 || flow.Scopes[0].Name != "widgets:write" || flow.Scopes[1].Name != "widgets:admin" {
		t.Errorf("scopes (source order): %+v", flow.Scopes)
	}

	root := mustItem(t, byID, "widgets")
	eq(t, "root summary", root.Summary, "A small illustrative REST API for the Docyard Demo.")
	for _, want := range []string{
		"#### Authentication",
		"```http",
		"- **License:** [MIT](https://opensource.org/licenses/MIT)",
		"- **Contact:** [Widgets team](https://example.com/support), [widgets@example.com](mailto:widgets@example.com)",
		"- **Terms of service:** [Terms of service](https://example.com/terms)",
	} {
		if !strings.Contains(root.Description, want) {
			t.Errorf("root description lacks %q:\n%s", want, root.Description)
		}
	}
	if len(root.See) != 1 || root.See[0].URL != "https://example.com/docs/widgets" || root.See[0].Text != "Guides and tutorials" {
		t.Errorf("root see: %+v", root.See)
	}
}

func TestWidgetsTagsAndOrder(t *testing.T) {
	f, byID := widgets(t)
	// Declared tags first, in order; every operation sits under its first tag.
	eqList(t, "root children", childrenOf(f, "widgets"), []string{"widgets", "metrics", "search", "admin", "schemas"})
	eqList(t, "widgets tag", childrenOf(f, "widgets.widgets"),
		[]string{"listWidgets", "createWidget", "searchWidgets", "getWidgetById", "replaceWidget", "updateWidget", "deleteWidget", "addSample"})
	eqList(t, "metrics tag", childrenOf(f, "widgets.metrics"), []string{"listSamples"})
	eqList(t, "search tag has no operation of its own", childrenOf(f, "widgets.search"), nil)
	eqList(t, "admin tag", childrenOf(f, "widgets.admin"), []string{"getHealth", "purgeWidgets"})

	// An operation with two tags is one item that lists both.
	search := mustItem(t, byID, "widgets.widgets.searchWidgets")
	eqList(t, "searchWidgets tags", search.HTTP.Tags, []string{"widgets", "search"})
	del := mustItem(t, byID, "widgets.widgets.deleteWidget")
	eqList(t, "deleteWidget tags", del.HTTP.Tags, []string{"widgets", "admin"})
	count := 0
	for _, it := range f.Items {
		if it.HTTP != nil && it.HTTP.OperationID == "deleteWidget" {
			count++
		}
	}
	eq(t, "deleteWidget items", count, 1)
	eq(t, "tag summary", mustItem(t, byID, "widgets.search").Summary, "Finding widgets by free text.")
	eq(t, "tag see", len(mustItem(t, byID, "widgets.widgets").See), 1)
}

func TestWidgetsParametersMerge(t *testing.T) {
	_, byID := widgets(t)

	// The path-level $ref parameter comes first, then the operation's own, with
	// operation-level $refs resolved.
	list := mustItem(t, byID, "widgets.widgets.listWidgets")
	var names []string
	for _, p := range list.Params {
		names = append(names, p.Name)
	}
	eqList(t, "listWidgets params", names, []string{"X-Request-Id", "kind", "status", "limit", "cursor", "createdAfter"})
	reqID := findParam(t, list, "X-Request-Id")
	eq(t, "X-Request-Id in", reqID.In, "header")
	eq(t, "X-Request-Id optional", reqID.Optional, true)
	eq(t, "X-Request-Id doc", reqID.Doc, "A caller-chosen ID echoed in logs, for tracing.\n\nConstraints: maximum length `64`.")
	eq(t, "kind type (schema ref)", findParam(t, list, "kind").Type, "WidgetKind")
	eq(t, "status type (array of refs)", findParam(t, list, "status").Type, "WidgetStatus[]")
	if d := findParam(t, list, "status").Doc; !strings.Contains(d, "Example: `[\"active\",\"draft\"]`.") {
		t.Errorf("status doc: %q", d)
	}
	limit := findParam(t, list, "limit")
	eq(t, "limit type", limit.Type, "integer (int32)")
	eq(t, "limit default", limit.Default, "20")
	eq(t, "limit optional", limit.Optional, true)
	eq(t, "limit doc", limit.Doc, "Maximum number of results per page.\n\nConstraints: minimum `1`, maximum `200`.")
	eq(t, "createdAfter type", findParam(t, list, "createdAfter").Type, "string (date-time)")

	get := mustItem(t, byID, "widgets.widgets.getWidgetById")
	id := findParam(t, get, "widgetId")
	eq(t, "widgetId in", id.In, "path")
	eq(t, "widgetId type", id.Type, "string (uuid)")
	eq(t, "widgetId optional", id.Optional, false)
	eq(t, "getWidgetById param count", len(get.Params), 2)

	samples := mustItem(t, byID, "widgets.metrics.listSamples")
	res := findParam(t, samples, "resolution")
	eq(t, "resolution type", res.Type, `"raw" | "minute" | "hour" | "day"`)
	eq(t, "resolution default", res.Default, `"raw"`)
	eq(t, "listSamples inherits widgetId", findParam(t, samples, "widgetId").In, "path")

	// A required parameter never carries a default, so Check accepts the item.
	for _, it := range byID {
		for _, p := range it.Params {
			if p.Default != "" && !p.Optional {
				t.Errorf("%s: parameter %s has a default but is required", it.ID, p.Name)
			}
		}
	}
}

func TestWidgetsBodiesAndResponses(t *testing.T) {
	_, byID := widgets(t)

	create := mustItem(t, byID, "widgets.widgets.createWidget")
	req := create.HTTP.Request
	eq(t, "request required", req.Required, true)
	eq(t, "request description (from $ref)", req.Description, "Widget to create or store")
	eq(t, "request content type", req.Content[0].Type, "WidgetInput")
	eq(t, "request examples", len(req.Content[0].Examples), 2)
	eq(t, "example title", req.Content[0].Examples[0].Title, "A numeric widget")
	eq(t, "example language", req.Content[0].Examples[0].Language, "json")
	eq(t, "example code", req.Content[0].Examples[0].Code, "{\n  \"name\": \"pressure gauge\",\n  \"kind\": \"numeric\",\n  \"unit\": \"kPa\"\n}")

	var statuses []string
	for _, r := range create.HTTP.Responses {
		statuses = append(statuses, r.Status)
	}
	eqList(t, "createWidget statuses (default last)", statuses, []string{"201", "400", "401", "409", "default"})
	created := findResponse(t, create, "201")
	eq(t, "201 type", created.Content[0].Type, "Widget")
	eq(t, "201 header", created.Headers[0].Name, "Location")
	eq(t, "201 header in", created.Headers[0].In, "header")
	eq(t, "201 header type", created.Headers[0].Type, "string (uri)")
	eq(t, "400 description (from $ref)", findResponse(t, create, "400").Description, "The request was malformed.")
	eq(t, "409 inline example", findResponse(t, create, "409").Content[0].Examples[0].Code, "{\n  \"code\": \"E_CONFLICT\",\n  \"message\": \"A widget named \\\"pressure gauge\\\" already exists.\"\n}")
	eq(t, "default type", findResponse(t, create, "default").Content[0].Type, "Error")
	eq(t, "returns is the first 2xx", create.Returns.Type, "Widget")
	eq(t, "returns doc", create.Returns.Doc, "Created")

	// Every status is kept, not only 200 and 201.
	list := mustItem(t, byID, "widgets.widgets.listWidgets")
	var listStatuses []string
	for _, r := range list.HTTP.Responses {
		listStatuses = append(listStatuses, r.Status)
	}
	eqList(t, "listWidgets statuses", listStatuses, []string{"200", "400", "401", "429", "default"})
	ok := findResponse(t, list, "200")
	eq(t, "rate limit header", ok.Headers[0].Name, "X-RateLimit-Remaining")
	eq(t, "rate limit header type", ok.Headers[0].Type, "integer")
	eq(t, "named examples", len(ok.Content[0].Examples), 2)
	eq(t, "named example title", ok.Content[0].Examples[1].Title, "No matches")
	eq(t, "429 header", findResponse(t, list, "429").Headers[0].Name, "Retry-After")

	// Several media types in one response stay in source order.
	samples := mustItem(t, byID, "widgets.metrics.listSamples")
	ok = findResponse(t, samples, "200")
	eq(t, "media types", len(ok.Content), 2)
	eq(t, "json media type", ok.Content[0].MediaType, "application/json")
	eq(t, "json type", ok.Content[0].Type, "Sample[]")
	eq(t, "csv media type", ok.Content[1].MediaType, "text/csv")
	eq(t, "csv type", ok.Content[1].Type, "string (binary)")

	// A non-JSON patch media type, and a success response without a body.
	patch := mustItem(t, byID, "widgets.widgets.updateWidget")
	eq(t, "patch media type", patch.HTTP.Request.Content[0].MediaType, "application/merge-patch+json")
	eq(t, "patch type", patch.HTTP.Request.Content[0].Type, "WidgetPatch")
	eq(t, "422 present", findResponse(t, patch, "422").Description, "The patch is well-formed but not applicable.")
	del := mustItem(t, byID, "widgets.widgets.deleteWidget")
	eq(t, "204 returns doc", del.Returns.Doc, "Deleted")
	eq(t, "204 returns type", del.Returns.Type, "")
	add := mustItem(t, byID, "widgets.widgets.addSample")
	eq(t, "202 is the primary response", add.Returns.Doc, "The sample was accepted for processing.")

	// An inline response schema is rendered, with its example.
	health := mustItem(t, byID, "widgets.admin.getHealth")
	body := findResponse(t, health, "200").Content[0]
	eq(t, "inline object type", body.Type, `{ status: "ok" | "degraded", uptimeSeconds?: integer (int64) }`)
	eq(t, "inline example", body.Examples[0].Code, "{\n  \"status\": \"ok\",\n  \"uptimeSeconds\": 86412\n}")
}

func TestWidgetsSecurity(t *testing.T) {
	_, byID := widgets(t)
	uses := func(it schema.Item) string {
		var alts []string
		for _, r := range it.HTTP.Security {
			var parts []string
			for _, u := range r.Schemes {
				p := u.Name
				if len(u.Scopes) > 0 {
					p += "[" + strings.Join(u.Scopes, ",") + "]"
				}
				parts = append(parts, p)
			}
			alts = append(alts, strings.Join(parts, "+"))
		}
		return strings.Join(alts, " | ")
	}
	eq(t, "inherited file-level security", uses(mustItem(t, byID, "widgets.widgets.listWidgets")), "ApiKeyAuth | BearerAuth")
	eq(t, "operation security replaces the file's", uses(mustItem(t, byID, "widgets.widgets.createWidget")), "BearerAuth | OAuth2[widgets:write]")
	eq(t, "scopes keep source order", uses(mustItem(t, byID, "widgets.widgets.deleteWidget")), "OAuth2[widgets:write,widgets:admin]")
	eq(t, "security: [] means none", len(mustItem(t, byID, "widgets.admin.getHealth").HTTP.Security), 0)
}

func TestWidgetsDeprecation(t *testing.T) {
	_, byID := widgets(t)
	search := mustItem(t, byID, "widgets.widgets.searchWidgets")
	if search.Deprecated == nil {
		t.Fatal("searchWidgets is not marked deprecated")
	}
	eq(t, "replacement", search.Deprecated.Replacement, "widgets.widgets.listWidgets")
	if !strings.Contains(search.Deprecated.Message, "[`listWidgets`](docyard:widgets.widgets.listWidgets)") {
		t.Errorf("deprecation message does not link the replacement: %q", search.Deprecated.Message)
	}
	if strings.Contains(search.Deprecated.Message, "Deprecated") {
		t.Errorf("the message repeats the word that the badge already shows: %q", search.Deprecated.Message)
	}
	eq(t, "description keeps the other paragraphs", search.Description, "Free-text search over names and notes.")
	if mustItem(t, byID, "widgets.widgets.listWidgets").Deprecated != nil {
		t.Error("listWidgets is not deprecated")
	}
}

func TestWidgetsSchemas(t *testing.T) {
	f, byID := widgets(t)

	kind := mustItem(t, byID, "widgets.schemas.WidgetKind")
	eq(t, "enum kind", kind.Kind, schema.KindEnum)
	eq(t, "enum signature", kind.Signature, "string enum")
	eq(t, "enum default", kind.Value, `"generic"`)
	eqList(t, "enum variants", childrenOf(f, "widgets.schemas.WidgetKind"), []string{"generic", "numeric"})
	v := mustItem(t, byID, "widgets.schemas.WidgetKind.numeric")
	eq(t, "variant kind", v.Kind, schema.KindVariant)
	eq(t, "variant value", v.Value, `"numeric"`)
	eq(t, "variant signature", v.Signature, `"numeric"`)

	// allOf: $ref members are bases, inline members' properties are fields.
	w := mustItem(t, byID, "widgets.schemas.Widget")
	eq(t, "Widget kind", w.Kind, schema.KindSchema)
	if len(w.Bases) != 1 || w.Bases[0] != (schema.Base{Text: "WidgetBase", ID: "widgets.schemas.WidgetBase", Relation: "extends"}) {
		t.Errorf("Widget bases: %+v", w.Bases)
	}
	eq(t, "Widget summary", w.Summary, "A widget tracked by the demo API.")
	eqList(t, "Widget fields (base fields are inherited, not repeated)", childrenOf(f, "widgets.schemas.Widget"),
		[]string{"id", "status", "unit", "samples", "createdAt", "updatedAt", "ownerEmail", "homepage", "thumbnail", "revision"})
	id := mustItem(t, byID, "widgets.schemas.Widget.id")
	eq(t, "id signature", id.Signature, "id: string (uuid)")
	eqList(t, "id modifiers", id.Modifiers, []string{"readonly"})
	upd := mustItem(t, byID, "widgets.schemas.Widget.updatedAt")
	eqList(t, "optional readonly modifiers (sorted)", upd.Modifiers, []string{"optional", "readonly"})
	eq(t, "nullable 3.0", mustItem(t, byID, "widgets.schemas.Widget.unit").Type, "string | null")
	eq(t, "array of numbers", mustItem(t, byID, "widgets.schemas.Widget.samples").Type, "number (double)[]")
	rev := mustItem(t, byID, "widgets.schemas.Widget.revision")
	eq(t, "constraints in the description", rev.Description, "Constraints: minimum `0`.")

	base := mustItem(t, byID, "widgets.schemas.WidgetBase")
	eq(t, "additionalProperties map", mustItem(t, byID, "widgets.schemas.WidgetBase.attributes").Type, "map<string, string>")
	tags := mustItem(t, byID, "widgets.schemas.WidgetBase.tags")
	eq(t, "tags description", tags.Summary, "Labels attached by the owner.")
	eq(t, "tags constraints", tags.Description, "Constraints: maximum items `10`, unique items.")
	eq(t, "note type", mustItem(t, byID, "widgets.schemas.WidgetBase.note").Type, "string | null")
	eq(t, "kind field type", mustItem(t, byID, "widgets.schemas.WidgetBase.kind").Type, "WidgetKind")
	name := mustItem(t, byID, "widgets.schemas.WidgetBase.name")
	eq(t, "name constraints", name.Description, "Constraints: minimum length `1`, maximum length `64`.")
	if len(name.Examples) != 1 || name.Examples[0].Code != `"pressure gauge"` {
		t.Errorf("name examples: %+v", name.Examples)
	}
	_ = base

	// Inline composition: allOf of one base and an inline object.
	input := mustItem(t, byID, "widgets.schemas.WidgetInput")
	eq(t, "input base", input.Bases[0].Text, "WidgetBase")
	eqList(t, "input fields", childrenOf(f, "widgets.schemas.WidgetInput"), []string{"unit"})

	// oneOf with a discriminator.
	sample := mustItem(t, byID, "widgets.schemas.Sample")
	eq(t, "union signature", sample.Signature, "GaugeSample | CounterSample")
	eq(t, "union subkind", sample.Subkind, "one-of")
	eq(t, "union refs", len(sample.Refs), 2)
	if len(sample.Sections) != 1 {
		t.Fatalf("Sample sections: %+v", sample.Sections)
	}
	for _, want := range []string{"`type` property", "- `gauge`: [GaugeSample](docyard:widgets.schemas.GaugeSample)", "- `counter`: [CounterSample](docyard:widgets.schemas.CounterSample)"} {
		if !strings.Contains(sample.Sections[0].Markdown, want) {
			t.Errorf("discriminator note lacks %q:\n%s", want, sample.Sections[0].Markdown)
		}
	}
	eq(t, "inline object array", mustItem(t, byID, "widgets.schemas.Error.details").Type, "{ field?: string, issue?: string }[]")
	eq(t, "page items", mustItem(t, byID, "widgets.schemas.WidgetPage.items").Type, "Widget[]")
	eq(t, "page ref", mustItem(t, byID, "widgets.schemas.WidgetPage.items").Refs[0].ID, "widgets.schemas.Widget")
}

func TestWidgetsEveryRefAndLinkResolves(t *testing.T) {
	// ValidateFile (in extract) checks every id and docyard: link; this adds that
	// every ref text really occurs in the strings the ref belongs to.
	f, _ := widgets(t)
	for _, it := range f.Items {
		var text []string
		text = append(text, it.Signature, it.Type)
		for _, p := range it.Params {
			text = append(text, p.Type)
		}
		if it.Returns != nil {
			text = append(text, it.Returns.Type)
		}
		if it.HTTP != nil {
			if it.HTTP.Request != nil {
				for _, c := range it.HTTP.Request.Content {
					text = append(text, c.Type)
				}
			}
			for _, r := range it.HTTP.Responses {
				for _, c := range r.Content {
					text = append(text, c.Type)
				}
				for _, h := range r.Headers {
					text = append(text, h.Type)
				}
			}
		}
		for _, b := range it.Bases {
			text = append(text, b.Text)
		}
		joined := strings.Join(text, "\n")
		for _, r := range it.Refs {
			if !strings.Contains(joined, r.Text) {
				t.Errorf("%s: ref %q does not occur in any type string", it.ID, r.Text)
			}
		}
	}
}
