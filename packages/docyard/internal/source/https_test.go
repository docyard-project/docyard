package source

import (
	"path/filepath"
	"testing"
)

func TestFetchHTTPS(t *testing.T) {
	s := newServer(t)
	s.handle("/specs/api.yaml", []byte("openapi: 3.1.0"))
	s.handleType("/spec", "application/json; charset=utf-8", []byte(`{"openapi": "3.1.0"}`))
	s.handle("/blob", []byte("?"))
	setVar(t, &HTTPClient, s.Client())
	cache := t.TempDir()

	f, err := Fetch(Spec{Kind: KindHTTPS, URL: s.URL + "/specs/api.yaml?raw=1"}, "", "openapi", "", cache)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(f.Path) != "api.yaml" || filepath.Dir(f.Path) != f.Root || read(t, f.Path) != "openapi: 3.1.0" || f.Checksum != "" {
		t.Errorf("got %+v", f)
	}

	// The document is downloaded again each time, since it has no version.
	s.handle("/specs/api.yaml", []byte("openapi: 3.1.1"))
	f, err = Fetch(Spec{Kind: KindHTTPS, URL: s.URL + "/specs/api.yaml?raw=1"}, "", "openapi", "", cache)
	if err != nil || read(t, f.Path) != "openapi: 3.1.1" {
		t.Errorf("refetch: got %+v, %v", f, err)
	}
	noTemp(t, cache)

	f, err = Fetch(Spec{Kind: KindHTTPS, URL: s.URL + "/spec"}, "", "openapi", "", cache)
	if err != nil || filepath.Ext(f.Path) != ".json" {
		t.Errorf("by content type: got %+v, %v", f, err)
	}

	_, err = Fetch(Spec{Kind: KindHTTPS, URL: s.URL + "/blob"}, "", "openapi", "", cache)
	wantErr(t, err, s.URL+"/blob", "JSON or YAML")
	_, err = Fetch(Spec{Kind: KindHTTPS, URL: s.URL + "/missing.json"}, "", "openapi", "", cache)
	wantErr(t, err, s.URL+"/missing.json", "404")
}
