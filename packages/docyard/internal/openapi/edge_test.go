package openapi_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/openapi"
	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

func TestRejectedSpecs(t *testing.T) {
	cases := []struct {
		name, ext, spec, want string
	}{
		{"swagger 2", ".yaml", "swagger: '2.0'\ninfo: {title: T, version: '1'}\npaths: {}\n", "Swagger 2.0"},
		{"no version field", ".yaml", "info: {title: T}\npaths: {}\n", "no openapi field"},
		{"openapi 2", ".yaml", "openapi: 2.0.0\ninfo: {title: T}\n", "OpenAPI 2.0.0"},
		{"future major", ".yaml", "openapi: 4.0.0\ninfo: {title: T}\n", "OpenAPI 4.0.0"},
		{"not an object", ".yaml", "- a\n- b\n", "not an OpenAPI document"},
		{"empty file", ".yaml", "", "not an OpenAPI document"},
		{"broken yaml", ".yaml", "openapi: 3.0.0\n  bad: [", "parse spec"},
		{"broken json", ".json", `{"openapi": "3.0.0",`, "parse spec"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			src := filepath.Join(t.TempDir(), "spec"+c.ext)
			if err := os.WriteFile(src, []byte(c.spec), 0o644); err != nil {
				t.Fatal(err)
			}
			_, err := openapi.Extract(openapi.Options{Name: "api", Src: src})
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("error %v, want one mentioning %q", err, c.want)
			}
		})
	}
	t.Run("swagger testdata names the file and the fix", func(t *testing.T) {
		_, err := openapi.Extract(openapi.Options{Name: "legacy", Src: filepath.Join("testdata", "swagger2.yaml")})
		if err == nil || !strings.Contains(err.Error(), "swagger2.yaml is a Swagger 2.0 document") || !strings.Contains(err.Error(), "OpenAPI 3") {
			t.Fatalf("error: %v", err)
		}
	})
}

func TestAcceptedVersions(t *testing.T) {
	for _, v := range []string{"3.0.0", "3.0.3", "3.1.0", "3.1.1", "3.0"} {
		spec := "openapi: '" + v + "'\ninfo: {title: T, version: '1'}\npaths: {}\n"
		f, _ := extractText(t, ".yaml", spec)
		eq(t, "tool version", f.Generator.ToolVersion, v)
	}
}

func TestJSONSpec(t *testing.T) {
	spec := `{
  "openapi": "3.0.3",
  "info": {"title": "JSON API", "version": "1", "description": "Uses \/ escapes and \u00e9 and \ud83d\ude00."},
  "paths": {
    "/items/{id}": {
      "get": {
        "operationId": "getItem",
        "parameters": [{"name": "id", "in": "path", "required": true, "schema": {"type": "string"}}],
        "responses": {"200": {"description": "ok", "content": {"application/json": {"schema": {"$ref": "#/components/schemas/Item"}, "example": {"b": 1, "a": [true, null, 1.5]}}}}}
      }
    }
  },
  "components": {"schemas": {"Item": {"type": "object", "properties": {"zeta": {"type": "string"}, "alpha": {"type": "string"}}}}}
}`
	f, byID := extractText(t, ".json", spec)
	eq(t, "spec copy keeps the extension", f.Spec, "api.openapi.json")
	eq(t, "escapes decoded", mustItem(t, byID, "api").Summary, "Uses / escapes and \u00e9 and \U0001F600.")
	// JSON object keys stay in document order, not sorted.
	eqList(t, "properties", childrenOf(f, "api.schemas.Item"), []string{"zeta", "alpha"})
	get := mustItem(t, byID, "api.default.getItem")
	eq(t, "example key order", findResponse(t, get, "200").Content[0].Examples[0].Code, "{\n  \"b\": 1,\n  \"a\": [\n    true,\n    null,\n    1.5\n  ]\n}")
}

func TestSourceOrder(t *testing.T) {
	// Paths, methods, tags, schemas, and properties come out as written, not
	// sorted.
	spec := `openapi: 3.0.0
info: {title: T, version: '1'}
tags: [{name: zebra}, {name: apple}]
paths:
  /z:
    post: {operationId: zPost, tags: [zebra], responses: {}}
    get: {operationId: zGet, tags: [zebra], responses: {}}
  /a:
    get: {operationId: aGet, tags: [zebra], responses: {}}
components:
  schemas:
    Zed: {type: object, properties: {b: {type: string}, a: {type: string}}}
    Alpha: {type: string, enum: [z, a]}
`
	f, _ := extractText(t, ".yaml", spec)
	eqList(t, "tags", childrenOf(f, "api"), []string{"zebra", "apple", "schemas"})
	eqList(t, "operations", childrenOf(f, "api.zebra"), []string{"zPost", "zGet", "aGet"})
	eqList(t, "schemas", childrenOf(f, "api.schemas"), []string{"Zed", "Alpha"})
	eqList(t, "fields", childrenOf(f, "api.schemas.Zed"), []string{"b", "a"})
	eqList(t, "variants", childrenOf(f, "api.schemas.Alpha"), []string{"z", "a"})
}

func TestOperationsWithoutIDsOrTags(t *testing.T) {
	spec := `openapi: 3.0.0
info: {title: T, version: '1'}
paths:
  /pets/{petId}/toys:
    get: {responses: {'200': {description: ok}}}
    parameters: [{name: petId, in: path, required: true, schema: {type: string}}]
`
	f, byID := extractText(t, ".yaml", spec)
	op := mustItem(t, byID, "api.default.get_pets_petId_toys")
	eq(t, "name", op.Name, "get_pets_petId_toys")
	eq(t, "no operation id", op.HTTP.OperationID, "")
	eq(t, "no tags", len(op.HTTP.Tags), 0)
	eq(t, "default tag synthesized", mustItem(t, byID, "api.default").Synthesized, true)
	eq(t, "path-level parameters apply when they follow the operation", len(op.Params), 1)
	eqList(t, "root children", childrenOf(f, "api"), []string{"default"})
}

func TestIDCollisions(t *testing.T) {
	spec := `openapi: 3.0.0
info: {title: T, version: '1'}
tags: [{name: schemas}]
paths:
  /a: {get: {operationId: same, tags: [schemas], responses: {}}}
  /b: {get: {operationId: same, tags: [schemas], responses: {}}}
components:
  schemas:
    Pet: {type: object}
    Pet.v2: {type: object}
    "Pet v3": {type: object}
`
	f, byID := extractText(t, ".yaml", spec)
	// The tag "schemas" claims the id first, so the schema group is disambiguated
	// and refs must use the allocated ids.
	group := ""
	for _, it := range f.Items {
		if it.Subkind == "schemas" {
			group = it.ID
		}
	}
	eq(t, "schema group id", group, "api.schemas~schemas")
	mustItem(t, byID, "api.schemas~schemas.Pet")
	eq(t, "dotted names are escaped, the name stays", mustItem(t, byID, "api.schemas~schemas.Pet%2Ev2").Name, "Pet.v2")
	eq(t, "spaces are escaped", mustItem(t, byID, "api.schemas~schemas.Pet%20v3").Name, "Pet v3")
	mustItem(t, byID, "api.schemas.same")
	mustItem(t, byID, "api.schemas.same~operation")
}

func TestRefsUseAllocatedIDs(t *testing.T) {
	spec := `openapi: 3.0.0
info: {title: T, version: '1'}
tags: [{name: schemas}]
paths:
  /a:
    get:
      operationId: getIt
      tags: [schemas]
      responses:
        '200': {description: ok, content: {application/json: {schema: {$ref: '#/components/schemas/Pet'}}}}
components:
  schemas:
    Pet: {type: object}
`
	_, byID := extractText(t, ".yaml", spec)
	op := mustItem(t, byID, "api.schemas.getIt")
	if len(op.Refs) != 1 || op.Refs[0].ID != "api.schemas~schemas.Pet" {
		t.Errorf("refs: %+v", op.Refs)
	}
}

func TestEnumSchemas(t *testing.T) {
	spec := withSchemas(`
Mixed: {enum: [1, two, 3.5, true, null]}
Ints: {type: integer, enum: [1, 2]}
Nullable: {type: [string, "null"], enum: [a, null]}
Empty: {type: string, enum: ["", a]}
Dotted: {type: string, enum: ["a.b", "c d"]}
Described:
  type: string
  enum: [on, off]
  x-enum-descriptions: [Switched on., Switched off.]
Pattern:
  oneOf:
    - {const: small, description: Up to 10.}
    - {const: large, title: Over 10}
`)
	f, byID := extractText(t, ".yaml", spec)

	mixed := mustItem(t, byID, "api.schemas.Mixed")
	eq(t, "mixed kind", mixed.Kind, schema.KindEnum)
	eq(t, "mixed signature has no base type", mixed.Signature, "enum | null")
	eqList(t, "mixed variants (null is not a variant)", childrenOf(f, "api.schemas.Mixed"), []string{"1", "two", "3.5", "true"})
	eq(t, "string variant value", mustItem(t, byID, "api.schemas.Mixed.two").Value, `"two"`)
	eq(t, "integer variant value", mustItem(t, byID, "api.schemas.Mixed.1").Value, "1")

	eq(t, "ints signature", mustItem(t, byID, "api.schemas.Ints").Signature, "integer enum")
	eq(t, "nullable signature", mustItem(t, byID, "api.schemas.Nullable").Signature, "string enum | null")
	eqList(t, "empty string variant is named by its literal", childrenOf(f, "api.schemas.Empty"), []string{`""`, "a"})
	eqList(t, "dotted variants", childrenOf(f, "api.schemas.Dotted"), []string{"a.b", "c d"})
	mustItem(t, byID, "api.schemas.Dotted.a%2Eb")

	on := mustItem(t, byID, "api.schemas.Described.on")
	eq(t, "variant description from x-enum-descriptions", on.Summary, "Switched on.")

	// A oneOf of constants is an enum too, with the members' descriptions.
	pattern := mustItem(t, byID, "api.schemas.Pattern")
	eq(t, "const oneOf kind", pattern.Kind, schema.KindEnum)
	eq(t, "const oneOf variant doc", mustItem(t, byID, "api.schemas.Pattern.small").Summary, "Up to 10.")
	eq(t, "const oneOf variant title", mustItem(t, byID, "api.schemas.Pattern.large").Summary, "Over 10")
}

func TestSchemaShapes(t *testing.T) {
	spec := withSchemas(strings.ReplaceAll(`
Alias: {$ref: "#/components/schemas/Base"}
Base:
  type: object
  title: Base object
  properties: {id: {type: string}}
Child:
  allOf:
    - $ref: "#/components/schemas/Base"
    - allOf:
        - $ref: "#/components/schemas/Mixin"
        - type: object
          required: [extra]
          properties: {extra: {type: string}}
Mixin: {type: object, properties: {m: {type: integer}}}
Shared:
  oneOf: [{$ref: "#/components/schemas/Base"}, {type: string}]
  properties: {kind: {type: string}}
Tags: {type: array, items: {type: string}, minItems: 1, description: "A list. It has tags."}
Names: {type: object, additionalProperties: {type: string}}
Hybrid:
  type: object
  properties: {a: {type: string}}
  additionalProperties: {$ref: "#/components/schemas/Base"}
Count: {type: integer, format: int64, minimum: 0, default: 5, deprecated: true, description: "Deprecated. Use ~Tags~ instead."}
Secret: {type: string, writeOnly: true}
Never: false
Anything: true
ReadOnlyProps:
  type: object
  properties:
    token: {type: string, readOnly: true, writeOnly: false}
    password: {type: string, writeOnly: true, description: The password.}
`, "~", "`"))
	f, byID := extractText(t, ".yaml", spec)

	alias := mustItem(t, byID, "api.schemas.Alias")
	eq(t, "alias subkind", alias.Subkind, "alias")
	eq(t, "alias signature", alias.Signature, "Base")
	eq(t, "alias ref", alias.Refs[0].ID, "api.schemas.Base")

	eq(t, "title as summary", mustItem(t, byID, "api.schemas.Base").Summary, "Base object")

	child := mustItem(t, byID, "api.schemas.Child")
	var bases []string
	for _, b := range child.Bases {
		bases = append(bases, b.Text)
	}
	eqList(t, "nested allOf bases", bases, []string{"Base", "Mixin"})
	eqList(t, "nested allOf fields", childrenOf(f, "api.schemas.Child"), []string{"extra"})
	eq(t, "required from a nested member", len(mustItem(t, byID, "api.schemas.Child.extra").Modifiers), 0)

	shared := mustItem(t, byID, "api.schemas.Shared")
	eq(t, "union with properties", shared.Signature, "Base | string")
	eqList(t, "union shared fields", childrenOf(f, "api.schemas.Shared"), []string{"kind"})

	tags := mustItem(t, byID, "api.schemas.Tags")
	eq(t, "array signature", tags.Signature, "string[]")
	eq(t, "array subkind", tags.Subkind, "array")
	eq(t, "array summary", tags.Summary, "A list.")
	eq(t, "array description keeps the rest and the constraints", tags.Description, "It has tags.\n\nConstraints: minimum items `1`.")

	names := mustItem(t, byID, "api.schemas.Names")
	eq(t, "map signature", names.Signature, "map<string, string>")
	eq(t, "map subkind", names.Subkind, "map")

	hybrid := mustItem(t, byID, "api.schemas.Hybrid")
	eq(t, "hybrid signature", hybrid.Signature, "object")
	eq(t, "hybrid note", hybrid.Description, "Properties that are not listed have the type `Base`.")

	count := mustItem(t, byID, "api.schemas.Count")
	eq(t, "integer signature", count.Signature, "integer (int64)")
	eq(t, "integer default", count.Value, "5")
	eq(t, "integer subkind", count.Subkind, "integer")
	eq(t, "integer constraints", count.Description, "Constraints: minimum `0`.")
	if count.Deprecated == nil || count.Deprecated.Replacement != "api.schemas.Tags" {
		t.Errorf("deprecated: %+v", count.Deprecated)
	}

	eq(t, "write-only note", mustItem(t, byID, "api.schemas.Secret").Description, "Write-only.")
	eq(t, "never", mustItem(t, byID, "api.schemas.Never").Signature, "never")
	eq(t, "anything", mustItem(t, byID, "api.schemas.Anything").Signature, "any")
	pw := mustItem(t, byID, "api.schemas.ReadOnlyProps.password")
	eq(t, "write-only field", pw.Description, "Write-only.")
	eq(t, "write-only summary", pw.Summary, "The password.")
	eqList(t, "readonly field", mustItem(t, byID, "api.schemas.ReadOnlyProps.token").Modifiers, []string{"optional", "readonly"})
}

func TestRefHandling(t *testing.T) {
	spec := `openapi: 3.0.0
info: {title: T, version: '1'}
paths:
  /a:
    get:
      operationId: getA
      parameters:
        - $ref: '#/components/parameters/Missing'
        - $ref: '#/components/parameters/LoopA'
        - name: ok
          in: query
          schema: {$ref: 'other.yaml#/Thing'}
        - name: dup
          in: query
          schema: {type: string}
        - name: dup
          in: header
          schema: {type: string}
        - name: bad
          in: nowhere
        - name: unknown
          in: query
          schema: {$ref: '#/components/schemas/Nope'}
      responses:
        '200': {$ref: '#/components/responses/Gone'}
        '201':
          description: ok
          content:
            application/json:
              schema: {$ref: '#/components/schemas/Loop'}
      security:
        - nothing: []
components:
  parameters:
    LoopA: {$ref: '#/components/parameters/LoopB'}
    LoopB: {$ref: '#/components/parameters/LoopA'}
  schemas:
    Loop: {$ref: '#/components/schemas/Loop2'}
    Loop2: {$ref: '#/components/schemas/Loop'}
    Selfish:
      type: object
      properties:
        again: {$ref: '#/components/schemas/Selfish/properties/again'}
`
	f, byID := extractText(t, ".yaml", spec)
	op := mustItem(t, byID, "api.default.getA")
	var names []string
	for _, p := range op.Params {
		names = append(names, p.Name)
	}
	eqList(t, "usable parameters", names, []string{"ok", "dup", "unknown"})
	eq(t, "external reference falls back to its last segment", findParam(t, op, "ok").Type, "Thing")
	eq(t, "unknown schema keeps its name", findParam(t, op, "unknown").Type, "Nope")
	eq(t, "no ref for an unknown schema", len(op.Refs), 1) // only Loop
	eq(t, "loop of aliases terminates", mustItem(t, byID, "api.schemas.Loop").Signature, "Loop2")
	eq(t, "self-referencing pointer terminates", mustItem(t, byID, "api.schemas.Selfish.again").Type, "again")
	eq(t, "only the reachable response", len(op.HTTP.Responses), 1)
	eq(t, "unknown security scheme is dropped", len(op.HTTP.Security), 0)

	var msgs []string
	for _, d := range f.Diagnostics {
		eq(t, "level", d.Level, schema.LevelWarning)
		msgs = append(msgs, d.Message)
	}
	joined := strings.Join(msgs, "\n")
	for _, want := range []string{
		`"#/components/parameters/Missing"`,
		"loops",
		`"other.yaml#/Thing" points outside this file`,
		"declared in two locations",
		"an in of path, query, header, or cookie",
		"not in components.schemas",
		`"#/components/responses/Gone"`,
		`names "nothing"`,
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("no diagnostic mentions %s; got:\n%s", want, joined)
		}
	}
}

func TestPathLevelOverride(t *testing.T) {
	spec := `openapi: 3.0.0
info: {title: T, version: '1'}
paths:
  /a/{id}:
    parameters:
      - {name: id, in: path, required: true, description: Path level, schema: {type: string}}
      - {name: v, in: query, description: Shared, schema: {type: string}}
    get:
      operationId: getA
      parameters:
        - {name: id, in: path, required: true, description: Operation level, schema: {type: integer}}
      responses: {}
    servers: [{url: 'https://path.example.com'}]
  /b:
    get:
      operationId: getB
      servers: [{url: 'https://op.example.com'}]
      responses: {}
`
	f, byID := extractText(t, ".yaml", spec)
	op := mustItem(t, byID, "api.default.getA")
	eq(t, "param count", len(op.Params), 2)
	id := findParam(t, op, "id")
	eq(t, "operation overrides path level", id.Doc, "Operation level")
	eq(t, "override type", id.Type, "integer")
	eq(t, "override keeps position", op.Params[0].Name, "id")
	eq(t, "path-level servers", op.HTTP.Servers[0].URL, "https://path.example.com")
	eq(t, "operation servers", mustItem(t, byID, "api.default.getB").HTTP.Servers[0].URL, "https://op.example.com")
	eq(t, "file servers stay empty", len(f.Servers), 0)
}

func TestYAMLAnchors(t *testing.T) {
	spec := `openapi: 3.0.0
info: {title: T, version: '1'}
x-common: &common
  description: Shared description.
  required: false
paths:
  /a:
    get:
      operationId: getA
      parameters:
        - <<: *common
          name: q
          in: query
          schema: {type: string}
      responses: {}
`
	_, byID := extractText(t, ".yaml", spec)
	q := findParam(t, mustItem(t, byID, "api.default.getA"), "q")
	eq(t, "merge key", q.Doc, "Shared description.")
}

func TestExamples(t *testing.T) {
	spec := `openapi: 3.0.0
info: {title: T, version: '1'}
paths:
  /a:
    post:
      operationId: post
      requestBody:
        content:
          application/xml:
            schema: {type: string}
            example: "<a>1</a>"
          text/csv:
            schema: {type: string}
            examples:
              rows: {summary: Two rows, description: Plain CSV., value: "a,b\n1,2\n"}
              ref: {$ref: '#/components/examples/Shared'}
              external: {externalValue: 'https://example.com/x.csv'}
          application/json:
            schema:
              type: object
              properties: {when: {type: string}}
              example: {when: 2020-01-02, n: 0x10, big: 1e3, yes: yes, nothing: ~}
      responses: {}
components:
  examples:
    Shared: {summary: Shared one, value: {a: 1}}
`
	_, byID := extractText(t, ".yaml", spec)
	body := mustItem(t, byID, "api.default.post").HTTP.Request.Content
	eq(t, "xml language", body[0].Examples[0].Language, "xml")
	eq(t, "xml code", body[0].Examples[0].Code, "<a>1</a>")
	csv := body[1].Examples
	eq(t, "csv examples (external values have no code)", len(csv), 2)
	eq(t, "csv title", csv[0].Title, "Two rows")
	eq(t, "csv text", csv[0].Text, "Plain CSV.")
	eq(t, "csv language", csv[0].Language, "text")
	eq(t, "csv code", csv[0].Code, "a,b\n1,2")
	eq(t, "referenced example", csv[1].Title, "Shared one")
	eq(t, "json value in csv example", csv[1].Language, "json")
	// Schema-level example of an inline schema, with YAML scalars as JSON.
	js := body[2].Examples[0]
	eq(t, "schema example", js.Code, "{\n  \"when\": \"2020-01-02\",\n  \"n\": 16,\n  \"big\": 1e3,\n  \"yes\": \"yes\",\n  \"nothing\": null\n}")
}

func TestServerVariables(t *testing.T) {
	spec := `openapi: 3.0.0
info: {title: T, version: '1'}
servers:
  - url: 'https://{region}.example.com:{port}/{base}'
    variables:
      region: {default: eu, enum: [eu, us], description: Data region}
      port: {default: '443'}
      base: {default: v1}
  - description: no url
paths: {}
`
	f, _ := extractText(t, ".yaml", spec)
	eq(t, "servers", len(f.Servers), 1)
	eq(t, "url", f.Servers[0].URL, "https://eu.example.com:443/v1")
	eq(t, "description", f.Servers[0].Description, "Data region. `region` is one of `eu` (default), `us`.")
}

func TestSecuritySchemeKinds(t *testing.T) {
	spec := `openapi: 3.0.0
info: {title: T, version: '1'}
security: [{oidc: []}, {}]
paths:
  /a: {get: {operationId: a, responses: {}}}
  /b: {get: {operationId: b, security: [{}], responses: {}}}
  /c: {get: {operationId: c, security: [{key: [], oidc: [openid]}], responses: {}}}
components:
  securitySchemes:
    key: {type: apiKey, in: query, name: token}
    oidc: {type: openIdConnect, openIdConnectUrl: 'https://auth.example.com/.well-known/openid-configuration', description: SSO.}
    tls: {type: mutualTLS}
    weird: {type: carrier-pigeon}
    basic: {type: http, scheme: basic}
    multi:
      type: oauth2
      flows:
        implicit: {authorizationUrl: 'https://a.example.com', scopes: {read: Read.}}
        clientCredentials: {tokenUrl: 'https://t.example.com', refreshUrl: 'https://r.example.com', scopes: {}}
`
	f, byID := extractText(t, ".yaml", spec)
	var names []string
	for _, s := range f.SecuritySchemes {
		names = append(names, s.Name)
	}
	eqList(t, "schemes (unknown type skipped)", names, []string{"key", "oidc", "tls", "basic", "multi"})
	eq(t, "oidc url", f.SecuritySchemes[1].OpenIDConnectURL, "https://auth.example.com/.well-known/openid-configuration")
	multi := f.SecuritySchemes[4]
	eq(t, "flows in source order", multi.Flows[0].Type+","+multi.Flows[1].Type, "implicit,clientCredentials")
	eq(t, "refresh url", multi.Flows[1].RefreshURL, "https://r.example.com")

	// An empty requirement ({}) is the "no authentication" alternative.
	a := mustItem(t, byID, "api.default.a").HTTP.Security
	eq(t, "alternatives with anonymous", len(a), 2)
	eq(t, "anonymous alternative has no schemes", len(a[1].Schemes), 0)
	eq(t, "only anonymous means none", len(mustItem(t, byID, "api.default.b").HTTP.Security), 0)
	c := mustItem(t, byID, "api.default.c").HTTP.Security
	eq(t, "combined schemes", len(c[0].Schemes), 2)
	eqList(t, "combined scopes", c[0].Schemes[1].Scopes, []string{"openid"})
}

func TestDeprecationMessageForms(t *testing.T) {
	spec := `openapi: 3.0.0
info: {title: T, version: '1'}
paths:
  /a:
    get:
      operationId: oldOne
      deprecated: true
      description: |
        Does the thing.

        Deprecated: replaced by ` + "`newOne`" + ` since 1.2.
      responses: {}
  /b:
    get:
      operationId: newOne
      description: Mentions deprecated but is not flagged. Use ` + "`oldOne`" + `.
      responses: {}
  /c:
    get:
      operationId: bare
      deprecated: true
      responses: {}
`
	_, byID := extractText(t, ".yaml", spec)
	old := mustItem(t, byID, "api.default.oldOne")
	eq(t, "replacement", old.Deprecated.Replacement, "api.default.newOne")
	eq(t, "message", old.Deprecated.Message, "replaced by [`newOne`](docyard:api.default.newOne) since 1.2.")
	eq(t, "summary comes from the description", old.Summary, "Does the thing.")
	eq(t, "description is empty after both are split off", old.Description, "")
	eq(t, "unflagged operation is not deprecated", mustItem(t, byID, "api.default.newOne").Deprecated == nil, true)
	bare := mustItem(t, byID, "api.default.bare")
	if bare.Deprecated == nil || bare.Deprecated.Message != "" {
		t.Errorf("bare deprecation: %+v", bare.Deprecated)
	}
}

func TestSummaryAndDescriptionSplit(t *testing.T) {
	spec := `openapi: 3.0.0
info:
  title: T
  version: '1'
  description: |
    First sentence of the API. More words follow here.

    Second paragraph.
tags:
  - {name: one, description: 'A tag that has one sentence.'}
  - {name: two, description: "Two sentences. Both stay in the description."}
  - {name: three, description: 'Use e.g. a list. Then more.'}
paths: {}
`
	_, byID := extractText(t, ".yaml", spec)
	root := mustItem(t, byID, "api")
	eq(t, "root summary", root.Summary, "First sentence of the API.")
	eq(t, "root description", root.Description, "More words follow here.\n\nSecond paragraph.")
	one := mustItem(t, byID, "api.one")
	eq(t, "single sentence tag summary", one.Summary, "A tag that has one sentence.")
	eq(t, "single sentence tag description", one.Description, "")
	two := mustItem(t, byID, "api.two")
	eq(t, "tag summary", two.Summary, "Two sentences.")
	eq(t, "tag description", two.Description, "Both stay in the description.")
	three := mustItem(t, byID, "api.three")
	eq(t, "abbreviations do not end the sentence", three.Summary, "Use e.g. a list.")
}

func TestMarkupIsCleaned(t *testing.T) {
	spec := `openapi: 3.0.0
info:
  title: 'T <b>bold</b>'
  version: '1'
  description: |
    # Big heading

    Text with <script>alert(1)</script> inside.

        indented code

    ` + "```" + `
    fence without language
    ` + "```" + `
paths: {}
`
	f, byID := extractText(t, ".yaml", spec)
	root := mustItem(t, byID, "api")
	if !strings.Contains(root.Description, `\<script>`) {
		t.Errorf("raw HTML is not escaped:\n%s", root.Description)
	}
	for _, bad := range []string{" <script>", "\n# Big", "\n    indented"} {
		if strings.Contains(root.Description, bad) {
			t.Errorf("description still contains %q:\n%s", bad, root.Description)
		}
	}
	if strings.Contains(f.Title, " <b>") {
		t.Errorf("title: %q", f.Title)
	}
}

func TestSourceLocations(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "api", "spec.yaml")
	if err := os.MkdirAll(filepath.Dir(src), 0o755); err != nil {
		t.Fatal(err)
	}
	spec := "openapi: 3.0.0\ninfo: {title: T, version: '1'}\npaths:\n  /a:\n    get:\n      operationId: getA\n      responses: {}\ncomponents:\n  schemas:\n    Pet:\n      type: object\n      properties:\n        name: {type: string}\n"
	if err := os.WriteFile(src, []byte(spec), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := openapi.Extract(openapi.Options{Name: "api", Src: src, Root: root})
	if err != nil {
		t.Fatal(err)
	}
	if err := schema.ValidateFile(*f); err != nil {
		t.Fatal(err)
	}
	byID := index(f)
	op := mustItem(t, byID, "api.default.getA")
	if op.Source == nil || op.Source.File != "api/spec.yaml" || op.Source.Line != 5 {
		t.Errorf("operation source: %+v", op.Source)
	}
	if s := mustItem(t, byID, "api.schemas.Pet").Source; s == nil || s.Line != 10 {
		t.Errorf("schema source: %+v", s)
	}
	if s := mustItem(t, byID, "api.schemas.Pet.name").Source; s == nil || s.Line != 13 {
		t.Errorf("field source: %+v", s)
	}

	// Without a project root there is no location to report.
	f, err = openapi.Extract(openapi.Options{Name: "api", Src: src})
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range f.Items {
		if it.Source != nil {
			t.Errorf("%s has a source without a project root", it.ID)
		}
	}

	// A spec outside the root has no project-relative path either.
	f, err = openapi.Extract(openapi.Options{Name: "api", Src: src, Root: filepath.Join(root, "elsewhere")})
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range f.Items {
		if it.Source != nil {
			t.Errorf("%s has a source outside the project root", it.ID)
		}
	}
}

func TestDocumentOrderChangesOutput(t *testing.T) {
	// Output follows the source, so swapping two schemas swaps their order and
	// nothing else.
	a := withSchemas("A: {type: string}\nB: {type: integer}\n")
	b := withSchemas("B: {type: integer}\nA: {type: string}\n")
	fa, _ := extractText(t, ".yaml", a)
	fb, _ := extractText(t, ".yaml", b)
	eqList(t, "a", childrenOf(fa, "api.schemas"), []string{"A", "B"})
	eqList(t, "b", childrenOf(fb, "api.schemas"), []string{"B", "A"})
}
