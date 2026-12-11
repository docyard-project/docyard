package site

import (
	"testing"

	"github.com/BurntSushi/toml"
)

func wrangler(t *testing.T, config string) map[string]any {
	t.Helper()
	var out map[string]any
	src := WranglerConfig(project(t, config).Config)
	if _, err := toml.Decode(src, &out); err != nil {
		t.Fatalf("%v\n%s", err, src)
	}
	return out
}

const worker = "[render]\ntarget = \"cloudflare-workers\"\n[deploy]\nproject_name = \"pets\"\n"

func TestWranglerConfigForAStaticWorkerServesAssetsOnly(t *testing.T) {
	got := wrangler(t, worker)
	// A static build has no server entry point; naming one fails the deploy.
	if _, ok := got["main"]; ok {
		t.Errorf("static worker names an entry point: %v", got)
	}
	if got["name"] != "pets" || got["assets"].(map[string]any)["directory"] != "." {
		t.Errorf("got %v", got)
	}
}

func TestWranglerConfigForAServerWorker(t *testing.T) {
	got := wrangler(t, "[render]\nmode = \"ssr\"\ntarget = \"cloudflare-workers\"\ncontent_runtime = \"d1\"\n[deploy]\nproject_name = \"pets\"\nd1_database_id = \"abc\"\n")
	assets := got["assets"].(map[string]any)
	if got["main"] != "server/index.mjs" || assets["directory"] != "public" || assets["binding"] != "ASSETS" {
		t.Errorf("got %v", got)
	}
	d1 := got["d1_databases"].([]map[string]any)[0]
	if d1["binding"] != "DB" || d1["database_id"] != "abc" || d1["database_name"] != "pets-content" {
		t.Errorf("d1 = %v", d1)
	}
}

func TestWranglerConfigNamesTheWorkerWithoutAProjectName(t *testing.T) {
	got := wrangler(t, "[site]\ntitle = \"My Pets!\"\n[render]\ntarget = \"cloudflare-workers\"\n")
	if got["name"] != "my-pets" {
		t.Errorf("name = %v", got["name"])
	}
}
