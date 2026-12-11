package openapi_test

import "testing"

// typeCases maps a property schema (YAML flow text) to its type string. Each
// runs as a property of one component schema, so the whole path (extract,
// render, validate) is exercised.
var typeCases = []struct {
	name, schema, want string
}{
	{"string", `{type: string}`, "string"},
	{"format", `{type: string, format: date-time}`, "string (date-time)"},
	{"integer format", `{type: integer, format: int32}`, "integer (int32)"},
	{"nullable 3.0", `{type: string, nullable: true}`, "string | null"},
	{"type array", `{type: [string, "null"]}`, "string | null"},
	{"type array of three", `{type: [string, integer, "null"]}`, "string | integer | null"},
	{"ref", `{$ref: "#/components/schemas/Other"}`, "Other"},
	{"nullable ref", `{allOf: [{$ref: "#/components/schemas/Other"}], nullable: true}`, "Other | null"},
	{"array of ref", `{type: array, items: {$ref: "#/components/schemas/Other"}}`, "Other[]"},
	{"array of arrays", `{type: array, items: {type: array, items: {type: integer}}}`, "integer[][]"},
	{"array without items", `{type: array}`, "any[]"},
	{"array of union", `{type: array, items: {oneOf: [{type: string}, {type: integer}]}}`, "(string | integer)[]"},
	{"array of enum", `{type: array, items: {enum: [a, b]}}`, `("a" | "b")[]`},
	{"enum", `{type: string, enum: [a, b]}`, `"a" | "b"`},
	{"integer enum", `{type: integer, enum: [1, 2, 3]}`, "1 | 2 | 3"},
	{"nullable enum", `{type: string, enum: [a, null]}`, `"a" | null`},
	{"nullable 3.0 enum", `{type: string, enum: [a], nullable: true}`, `"a" | null`},
	{"const", `{const: 7}`, "7"},
	{"oneOf", `{oneOf: [{type: string}, {$ref: "#/components/schemas/Other"}]}`, "string | Other"},
	{"anyOf", `{anyOf: [{type: string}, {type: "null"}]}`, "string | null"},
	{"allOf", `{allOf: [{$ref: "#/components/schemas/Other"}, {$ref: "#/components/schemas/Third"}]}`, "Other & Third"},
	{"allOf with properties", `{allOf: [{$ref: "#/components/schemas/Other"}], properties: {x: {type: string}}}`, "Other & { x?: string }"},
	{"map", `{type: object, additionalProperties: {type: integer}}`, "map<string, integer>"},
	{"map of refs", `{type: object, additionalProperties: {$ref: "#/components/schemas/Other"}}`, "map<string, Other>"},
	{"free object", `{type: object}`, "object"},
	{"object with additionalProperties true", `{type: object, additionalProperties: true}`, "object"},
	{"inline object", `{type: object, required: [a], properties: {a: {type: string}, b: {type: integer}}}`, "{ a: string, b?: integer }"},
	{"inline object, quoted key", `{type: object, properties: {"x-y": {type: string}}}`, `{ "x-y"?: string }`},
	{"nested inline objects stop at two levels", `{type: object, properties: {a: {type: object, properties: {b: {type: object, properties: {c: {type: string}}}}}}}`, "{ a?: { b?: object } }"},
	{"tuple", `{type: array, prefixItems: [{type: string}, {type: integer}]}`, "[string, integer]"},
	{"any", `{}`, "any"},
	{"true schema", `true`, "any"},
	{"local ref outside components/schemas is inlined", `{$ref: "#/components/schemas/Other/properties/id"}`, "integer"},
	{"unknown keyword is ignored", `{type: string, x-extension: 1}`, "string"},
	{"properties without type", `{properties: {a: {type: string}}}`, "{ a?: string }"},
	{"items without type", `{items: {type: string}}`, "string[]"},
}

func TestTypeStrings(t *testing.T) {
	spec := "Other:\n  type: object\n  properties:\n    id: {type: integer}\nThird:\n  type: object\nHolder:\n  type: object\n  properties:\n"
	for _, c := range typeCases {
		spec += "    \"" + c.name + "\": " + c.schema + "\n"
	}
	_, byID := extractText(t, ".yaml", withSchemas(spec))
	for _, c := range typeCases {
		got := mustItem(t, byID, "api.schemas.Holder."+idSegment(c.name)).Type
		if got != c.want {
			t.Errorf("%s: type of %s is %q, want %q", c.name, c.schema, got, c.want)
		}
	}
}

// idSegment is the id segment of a property name made of letters, digits,
// spaces, and commas, as the test names are: everything else is escaped.
func idSegment(name string) string {
	out := ""
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-':
			out += string(r)
		default:
			out += "%" + hex2(byte(r))
		}
	}
	return out
}

func hex2(b byte) string {
	const digits = "0123456789ABCDEF"
	return string([]byte{digits[b>>4], digits[b&15]})
}
