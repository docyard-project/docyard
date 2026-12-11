package openapi_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

func gadgets(t *testing.T) (*schema.File, map[string]schema.Item) {
	t.Helper()
	return extract(t, "gadgets", filepath.Join("testdata", "openapi31.yaml"))
}

func TestOpenAPI31TypeArrays(t *testing.T) {
	f, byID := gadgets(t)
	eq(t, "spec version", f.Generator.ToolVersion, "3.1.0")
	eq(t, "title", f.Title, "Gadgets")

	list := mustItem(t, byID, "gadgets.gadgets.listGadgets")
	color := findParam(t, list, "color")
	eq(t, "nullable enum parameter", color.Type, `"red" | "green" | "blue" | null`)
	eq(t, "color doc", color.Doc, "Filter by color, or pass nothing for all colors.")
	limit := findParam(t, list, "limit")
	eq(t, "limit type", limit.Type, "integer")
	eq(t, "limit default", limit.Default, "25")
	eq(t, "limit constraints (3.1 numeric exclusiveMinimum)", limit.Doc, "Constraints: exclusive minimum `0`, maximum `100`.")

	get := mustItem(t, byID, "gadgets.gadgets.getGadget")
	eq(t, "multi-type path parameter", findParam(t, get, "gadgetId").Type, "integer | string")
	eq(t, "404 without content", len(findResponse(t, get, "404").Content), 0)

	nick := mustItem(t, byID, "gadgets.schemas.Gadget.nickname")
	eq(t, "nickname type", nick.Type, "string | null")
	eq(t, "nickname signature", nick.Signature, "nickname?: string | null")
	eq(t, "nickname summary", nick.Summary, "An optional short name.")
	eq(t, "weight type", mustItem(t, byID, "gadgets.schemas.Gadget.weightGrams").Type, "number | null")
	eq(t, "tuple", mustItem(t, byID, "gadgets.schemas.Gadget.dimensions").Type, "[number, number, number]")
	eq(t, "const", mustItem(t, byID, "gadgets.schemas.Gadget.kind").Type, `"gadget"`)
	eq(t, "int64", mustItem(t, byID, "gadgets.schemas.Gadget.id").Type, "integer (int64)")

	// A $ref with a sibling description (3.1) keeps the description.
	parent := mustItem(t, byID, "gadgets.schemas.Gadget.parent")
	eq(t, "self reference", parent.Type, "Gadget")
	eq(t, "sibling description", parent.Summary, "The gadget this one was derived from.")
	if len(parent.Refs) != 1 || parent.Refs[0].ID != "gadgets.schemas.Gadget" {
		t.Errorf("parent refs: %+v", parent.Refs)
	}
}

func TestOpenAPI31Webhooks(t *testing.T) {
	f, byID := gadgets(t)
	group := mustItem(t, byID, "gadgets.webhooks")
	eq(t, "group subkind", group.Subkind, "webhooks")
	eq(t, "group synthesized", group.Synthesized, true)

	hook := mustItem(t, byID, "gadgets.webhooks.onGadgetRestocked")
	eq(t, "parent", hook.Parent, "gadgets.webhooks")
	eq(t, "method", hook.HTTP.Method, "POST")
	eq(t, "route", hook.HTTP.Route, "/gadgetRestocked")
	eq(t, "signature", hook.Signature, "POST /gadgetRestocked")
	eq(t, "operation id", hook.HTTP.OperationID, "onGadgetRestocked")
	eq(t, "body", hook.HTTP.Request.Content[0].Type, "Gadget")
	eq(t, "required defaults to false", hook.HTTP.Request.Required, false)
	eqList(t, "root children", childrenOf(f, "gadgets"), []string{"gadgets", "inventory", "webhooks", "schemas"})
}

func TestOpenAPI31MultipleTags(t *testing.T) {
	f, byID := gadgets(t)
	create := mustItem(t, byID, "gadgets.gadgets.createGadget")
	eqList(t, "tags", create.HTTP.Tags, []string{"gadgets", "inventory"})
	eqList(t, "gadgets tag children", childrenOf(f, "gadgets.gadgets"), []string{"listGadgets", "createGadget", "getGadget"})
	eqList(t, "inventory tag children (the item is not duplicated)", childrenOf(f, "gadgets.inventory"), nil)
	eq(t, "inventory tag summary", mustItem(t, byID, "gadgets.inventory").Summary, "Stock levels")
}

func TestOpenAPI31InfoAndServers(t *testing.T) {
	f, byID := gadgets(t)
	eq(t, "server", f.Servers[0].URL, "https://gadgets.example.com/api")
	root := mustItem(t, byID, "gadgets")
	eq(t, "summary from info.summary", root.Summary, "A catalog of gadgets.")
	if !strings.Contains(root.Description, "An OpenAPI 3.1 document") || !strings.Contains(root.Description, "- **License:** [Apache 2.0](https://spdx.org/licenses/Apache-2.0.html)") {
		t.Errorf("root description:\n%s", root.Description)
	}
	// With no securitySchemes there is nothing to authorize against.
	if len(f.SecuritySchemes) != 0 || len(mustItem(t, byID, "gadgets.gadgets.listGadgets").HTTP.Security) != 0 {
		t.Error("unexpected security")
	}
}
