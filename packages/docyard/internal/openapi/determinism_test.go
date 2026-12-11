package openapi_test

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/openapi"
	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

// A copy of the demo site's spec; the tests assert on its content, so it is
// kept here and does not change with the demo.
const widgetsSpec = "testdata/widgets.openapi.yaml"

// specs lists the specs every test below runs over.
func specs() map[string]string {
	return map[string]string{
		"petstore": filepath.Join("testdata", "petstore.yaml"),
		"gadgets":  filepath.Join("testdata", "openapi31.yaml"),
		"widgets":  widgetsSpec,
	}
}

func TestOutputIsDeterministic(t *testing.T) {
	for name, src := range specs() {
		t.Run(name, func(t *testing.T) {
			var first []byte
			for run := 0; run < 60; run++ {
				f, err := openapi.Extract(openapi.Options{Name: name, Src: src})
				if err != nil {
					t.Fatalf("Extract: %v", err)
				}
				got, err := schema.Marshal(*f)
				if err != nil {
					t.Fatal(err)
				}
				if first == nil {
					first = got
				} else if !bytes.Equal(first, got) {
					t.Fatalf("run %d differs from run 0", run)
				}
			}
		})
	}
}

func TestSwagger2IsRejected(t *testing.T) {
	_, err := openapi.Extract(openapi.Options{Name: "legacy", Src: filepath.Join("testdata", "swagger2.yaml")})
	if err == nil {
		t.Fatal("Swagger 2.0 was accepted")
	}
}
