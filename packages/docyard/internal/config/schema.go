package config

import _ "embed"

//go:embed schema.json
var schema []byte

// Schema is the JSON Schema of docyard.toml, for editors and other tools.
func Schema() []byte { return schema }
