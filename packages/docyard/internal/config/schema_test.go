package config_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
)

type node struct {
	Type                 string           `json:"type"`
	Enum                 []string         `json:"enum"`
	Properties           map[string]*node `json:"properties"`
	Items                *node            `json:"items"`
	AdditionalProperties json.RawMessage  `json:"additionalProperties"`
}

func schemaRoot(t *testing.T) *node {
	t.Helper()
	var root node
	if err := json.Unmarshal(config.Schema(), &root); err != nil {
		t.Fatalf("schema is not JSON: %v", err)
	}
	return &root
}

// structKeys lists every dotted TOML key the Go types decode.
func structKeys(prefix string, typ reflect.Type, out *[]string) {
	for typ.Kind() == reflect.Pointer || typ.Kind() == reflect.Slice {
		typ = typ.Elem()
	}
	if typ.Kind() != reflect.Struct {
		return
	}
	for i := range typ.NumField() {
		f := typ.Field(i)
		name := strings.Split(f.Tag.Get("toml"), ",")[0]
		if name == "" {
			continue
		}
		*out = append(*out, prefix+name)
		structKeys(prefix+name+".", f.Type, out)
	}
}

func schemaKeys(prefix string, n *node, out *[]string) {
	if n.Items != nil {
		n = n.Items
	}
	for name, child := range n.Properties {
		*out = append(*out, prefix+name)
		schemaKeys(prefix+name+".", child, out)
	}
}

func TestSchemaDescribesExactlyTheConfigKeys(t *testing.T) {
	var want, got []string
	structKeys("", reflect.TypeOf(config.Config{}), &want)
	schemaKeys("", schemaRoot(t), &got)
	sort.Strings(want)
	sort.Strings(got)
	if fmt.Sprint(want) != fmt.Sprint(got) {
		t.Errorf("schema keys differ\nconfig: %v\nschema: %v", want, got)
	}
}

func TestSchemaRejectsUnknownKeys(t *testing.T) {
	var walk func(path string, n *node)
	walk = func(path string, n *node) {
		if n.Items != nil {
			walk(path+"[]", n.Items)
		}
		if len(n.Properties) > 0 && string(n.AdditionalProperties) != "false" {
			t.Errorf("%s: tables with fixed keys must set additionalProperties false", path)
		}
		for name, child := range n.Properties {
			walk(path+"."+name, child)
		}
	}
	walk("config", schemaRoot(t))
}

// Every value the schema offers must be one the loader accepts.
func TestSchemaEnumsMatchValidation(t *testing.T) {
	var walk func(path []string, n *node)
	walk = func(path []string, n *node) {
		for _, value := range n.Enum {
			c := &config.Config{}
			field := reflect.ValueOf(c).Elem()
			for _, key := range path {
				if field.Kind() == reflect.Pointer {
					field.Set(reflect.New(field.Type().Elem()))
					field = field.Elem()
				}
				if field.Kind() == reflect.Slice {
					field.Set(reflect.MakeSlice(field.Type(), 1, 1))
					field = field.Index(0)
				}
				for i := range field.NumField() {
					if strings.Split(field.Type().Field(i).Tag.Get("toml"), ",")[0] == key {
						field = field.Field(i)
						break
					}
				}
			}
			field.SetString(value)
			err := c.Validate()
			// The error names the key, so a rejection of another key's value
			// (an empty test configuration fails several) is not counted.
			// A key inside a list is reported with its index, as api[0].language.
			quoted := make([]string, len(path))
			for i, p := range path {
				quoted[i] = regexp.QuoteMeta(p)
			}
			rejected := regexp.MustCompile(strings.Join(quoted, `(?:\[\d+\])?\.`) + `(?:\[\d+\])?: ` + regexp.QuoteMeta(fmt.Sprintf("%q", value)) + ` is not`)
			if err != nil && rejected.MatchString(err.Error()) {
				t.Errorf("%s: schema offers %q, which validation rejects", strings.Join(path, "."), value)
			}
		}
		child := n
		if n.Items != nil {
			child = n.Items
		}
		for name, next := range child.Properties {
			walk(append(append([]string{}, path...), name), next)
		}
	}
	walk(nil, schemaRoot(t))
}
