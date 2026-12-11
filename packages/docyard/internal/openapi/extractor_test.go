package openapi_test

import (
	"path/filepath"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/openapi"
	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

func TestExtractPetstore(t *testing.T) {
	f, byID := extract(t, "petstore", filepath.Join("testdata", "petstore.yaml"))

	eq(t, "version", f.Version, "1.0.0")
	eq(t, "title", f.Title, "Petstore")
	eq(t, "spec filename", f.Spec, "petstore.openapi.yaml")
	eq(t, "root", f.Root, "petstore")
	eq(t, "language", f.Language, schema.LangOpenAPI)
	eq(t, "tool version", f.Generator.ToolVersion, "3.0.0")
	if len(f.SpecContent) == 0 {
		t.Error("raw spec bytes: got empty")
	}

	root := mustItem(t, byID, "petstore")
	eq(t, "root subkind", root.Subkind, "api")
	eq(t, "root summary", root.Summary, "A sample pet store API.")
	eq(t, "root description", root.Description, "")

	pets := mustItem(t, byID, "petstore.pets")
	eq(t, "pets kind", pets.Kind, schema.KindModule)
	eq(t, "pets subkind", pets.Subkind, "tag")
	eq(t, "pets summary", pets.Summary, "Operations on pets")
	eqList(t, "pets children", childrenOf(f, "petstore.pets"), []string{"listPets", "createPet", "showPetById"})

	list := mustItem(t, byID, "petstore.pets.listPets")
	eq(t, "listPets signature", list.Signature, "GET /pets")
	eq(t, "listPets subkind", list.Subkind, "get")
	eq(t, "operationId", list.HTTP.OperationID, "listPets")
	limit := findParam(t, list, "limit")
	eq(t, "limit type", limit.Type, "integer")
	eq(t, "limit in", limit.In, "query")
	eq(t, "limit optional", limit.Optional, true)
	eq(t, "limit doc", limit.Doc, "Maximum number of results")
	eq(t, "listPets returns", list.Returns.Type, "any[]")

	create := mustItem(t, byID, "petstore.pets.createPet")
	eq(t, "request required", create.HTTP.Request.Required, true)
	eq(t, "request description", create.HTTP.Request.Description, "Pet to add")
	eq(t, "request type", create.HTTP.Request.Content[0].Type, "Pet")
	eq(t, "createPet returns doc", create.Returns.Doc, "Created")
	eq(t, "createPet returns type", create.Returns.Type, "")
	if len(create.Refs) != 1 || create.Refs[0] != (schema.Ref{Text: "Pet", ID: "petstore.schemas.Pet"}) {
		t.Errorf("createPet refs: %+v", create.Refs)
	}

	show := mustItem(t, byID, "petstore.pets.showPetById")
	petID := findParam(t, show, "petId")
	eq(t, "path parameter is required", petID.Optional, false)
	eq(t, "showPetById returns", show.Returns.Type, "Pet")

	pet := mustItem(t, byID, "petstore.schemas.Pet")
	eq(t, "Pet kind", pet.Kind, schema.KindSchema)
	eq(t, "Pet subkind", pet.Subkind, "object")
	eq(t, "Pet summary", pet.Summary, "A pet object")
	eq(t, "Pet description", pet.Description, "")
	eqList(t, "Pet fields", childrenOf(f, "petstore.schemas.Pet"), []string{"id", "name", "tag"})
	tag := mustItem(t, byID, "petstore.schemas.Pet.tag")
	eq(t, "tag signature", tag.Signature, "tag?: string")
	eqList(t, "tag modifiers", tag.Modifiers, []string{"optional"})
	name := mustItem(t, byID, "petstore.schemas.Pet.name")
	eq(t, "name signature", name.Signature, "name: string")
	eq(t, "name modifiers", len(name.Modifiers), 0)
}

func TestDefaultName(t *testing.T) {
	for src, want := range map[string]string{
		"api/widgets.openapi.yaml":     "widgets",
		"widgets.openapi.json":         "widgets",
		"petstore.yaml":                "petstore",
		"/abs/path/openapi.yaml":       "openapi",
		"service.swagger.yml":          "service",
		".openapi.yaml":                ".openapi",
		"my.api.v2.openapi.yaml":       "my.api.v2",
		"nested/dir/rest-api.yml":      "rest-api",
		"widgets.openapi.openapi.yaml": "widgets.openapi",
	} {
		eq(t, "DefaultName("+src+")", openapi.DefaultName(src), want)
	}
}

func TestEmptyNameUsesDefaultName(t *testing.T) {
	f, err := openapi.Extract(openapi.Options{Src: filepath.Join("testdata", "petstore.yaml")})
	if err != nil {
		t.Fatal(err)
	}
	eq(t, "name", f.Name, "petstore")
	eq(t, "root", f.Root, "petstore")
}

func TestExtractUnsupportedExtension(t *testing.T) {
	_, err := openapi.Extract(openapi.Options{Name: "api", Src: "spec.toml"})
	if err == nil {
		t.Fatal("expected error for unsupported extension")
	}
}

func TestExtractMissingFile(t *testing.T) {
	_, err := openapi.Extract(openapi.Options{Name: "api", Src: "testdata/does-not-exist.yaml"})
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}
