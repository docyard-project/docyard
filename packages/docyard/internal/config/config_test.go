package config_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
)

func write(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func load(t *testing.T, body string) (*config.Config, error) {
	t.Helper()
	return config.Load(write(t, t.TempDir(), "docyard.toml", body))
}

func TestLoadAppliesDefaults(t *testing.T) {
	cfg, err := load(t, "")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	for _, c := range []struct{ name, got, want string }{
		{"site.title", cfg.Site.Title, "Docs"},
		{"site.content", cfg.Site.Content, "docs"},
		{"site.output", cfg.Site.Output, "dist"},
		{"site.navigation", cfg.Site.Navigation, ""},
		{"site.og_image.template", cfg.Site.OGImage.Template, "DocyardCard"},
		{"search.backend", cfg.Search.Backend, "content"},
		{"render.mode", cfg.Render.Mode, "static"},
		{"render.target", cfg.Render.Target, "node"},
		{"render.content_runtime", cfg.Render.ContentRuntime, "build"},
		{"deploy.provider", cfg.Deploy.Provider, "none"},
		{"python.index_path", cfg.Python.IndexPath, "simple"},
	} {
		if c.got != c.want {
			t.Errorf("%s = %q, want %q", c.name, c.got, c.want)
		}
	}
	if !cfg.Site.OGImage.IsEnabled() {
		t.Error("og_image should be enabled by default")
	}
	if !cfg.Site.WantsSitemap() {
		t.Error("a sitemap should be on by default")
	}
	if !cfg.Site.WantsMarkdownPages() {
		t.Error("Markdown pages should be on by default")
	}
	if !cfg.Site.WantsLLMs() {
		t.Error("llms.txt should be on by default")
	}
	if !cfg.Site.ShowsPageActions() {
		t.Error("page actions should be on by default")
	}
	if cfg.Dev.Port != 3000 {
		t.Errorf("dev.port = %d, want 3000", cfg.Dev.Port)
	}
	if cfg.Versions != nil {
		t.Error("versions should stay unset when the table is absent")
	}
}

func TestWantsSitemap(t *testing.T) {
	cases := []struct {
		name, body string
		want       bool
	}{
		{"default", "", true},
		{"turned off", "[site]\nsitemap = false", false},
		{"turned on", "[site]\nsitemap = true", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cfg, err := load(t, c.body)
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if got := cfg.Site.WantsSitemap(); got != c.want {
				t.Errorf("WantsSitemap() = %v, want %v", got, c.want)
			}
		})
	}
}

func TestPageSettings(t *testing.T) {
	cases := []struct {
		name, body                       string
		markdownPages, llms, pageActions bool
	}{
		{"default", "", true, true, true},
		{"markdown pages off", "[site]\nmarkdown_pages = false", false, true, true},
		{"llms off", "[site]\nllms = false", true, false, true},
		{"page actions off", "[site]\npage_actions = false", true, true, false},
		{"all on", "[site]\nmarkdown_pages = true\nllms = true\npage_actions = true", true, true, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cfg, err := load(t, c.body)
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if got := cfg.Site.WantsMarkdownPages(); got != c.markdownPages {
				t.Errorf("WantsMarkdownPages() = %v, want %v", got, c.markdownPages)
			}
			if got := cfg.Site.WantsLLMs(); got != c.llms {
				t.Errorf("WantsLLMs() = %v, want %v", got, c.llms)
			}
			if got := cfg.Site.ShowsPageActions(); got != c.pageActions {
				t.Errorf("ShowsPageActions() = %v, want %v", got, c.pageActions)
			}
		})
	}
}

func TestLoadReadsEveryTable(t *testing.T) {
	cfg, err := load(t, `
[site]
title = "My Project"
url = "https://example.github.io/my-project"
logo = { light = "/l.svg", dark = "/d.svg" }
og_image = { enabled = false }

[[footer.columns]]
title = "Docs"
links = [{ label = "Guide", to = "/docs" }]

[search]
backend = "algolia"
algolia = { app_id = "A", api_key = "K", index_name = "I" }

[[api]]
language = "python"
name = "mypkg"
src = "src/mypkg"

[[api]]
language = "rust"
src = "crates/core"

[python]
packages = [{ name = "mylib", src = "." }]

[versions]
exclude = ["v1.0"]

[render]
route_rules = { "/admin/**" = { ssr = false } }
prerender = ["/extra"]

[env]
MY_FLAG = "1"
`)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !cfg.Site.Logo.ShowsText() {
		t.Errorf("the title is shown beside a logo unless text = false: %+v", cfg.Site.Logo)
	}
	if cfg.Site.Logo.Dark != "/d.svg" || cfg.Site.OGImage.IsEnabled() {
		t.Errorf("site tables not read: %+v", cfg.Site)
	}
	if len(cfg.Footer.Columns) != 1 || cfg.Footer.Columns[0].Links[0].To != "/docs" {
		t.Errorf("footer not read: %+v", cfg.Footer)
	}
	if cfg.Search.Algolia.IndexName != "I" {
		t.Errorf("algolia not read: %+v", cfg.Search)
	}
	if len(cfg.APIs) != 2 || cfg.APIs[1].Src != "crates/core" {
		t.Errorf("apis not read: %+v", cfg.APIs)
	}
	if cfg.Versions == nil || cfg.Versions.Granularity != "minor" || cfg.Versions.Exclude[0] != "v1.0" {
		t.Errorf("versions not read or not defaulted: %+v", cfg.Versions)
	}
	if cfg.Render.RouteRules["/admin/**"]["ssr"] != false {
		t.Errorf("route_rules not read: %+v", cfg.Render.RouteRules)
	}
	if cfg.Env["MY_FLAG"] != "1" {
		t.Errorf("env not read: %+v", cfg.Env)
	}
}

func TestLoadReadsNestedRouteRules(t *testing.T) {
	cfg, err := load(t, `
[render.route_rules]
"/assets/**" = { headers = { cache-control = "public, max-age=31536000" } }
"/old" = { redirect = { to = "/new", statusCode = 301 } }
"/feed.xml" = { cache = { maxAge = 3600, varies = ["accept"] }, swr = 60 }
`)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	rules := cfg.Render.RouteRules
	headers, _ := rules["/assets/**"]["headers"].(map[string]any)
	if headers["cache-control"] != "public, max-age=31536000" {
		t.Errorf("headers not read: %#v", rules["/assets/**"])
	}
	redirect, _ := rules["/old"]["redirect"].(map[string]any)
	if redirect["to"] != "/new" || redirect["statusCode"] != int64(301) {
		t.Errorf("redirect not read: %#v", rules["/old"])
	}
	cache, _ := rules["/feed.xml"]["cache"].(map[string]any)
	if cache["maxAge"] != int64(3600) || rules["/feed.xml"]["swr"] != int64(60) {
		t.Errorf("cache not read: %#v", rules["/feed.xml"])
	}
}

func TestLoadRejectsUnknownKeys(t *testing.T) {
	_, err := load(t, "[site]\ntitel = \"typo\"\n")
	if err == nil || !strings.Contains(err.Error(), "site.titel") {
		t.Fatalf("want an error naming site.titel, got %v", err)
	}
}

// familySite is a site address for the [family] cases; familyMember starts a
// member's [family] table.
const (
	familySite   = "[site]\nurl = \"https://docs.khws.io\"\n"
	familyMember = "[family]\nroot = \"git+https://github.com/o/o.github.io\"\n"
)

// Every rule below was an evaluation-time assertion in the Nix module the CLI
// replaces; each case names the key a user has to change.
// A host with a combining mark gets the advice without an xn-- form, which
// could name another host (see asciiHost).
func TestNonASCIIHostWithACombiningMarkNamesNoForm(t *testing.T) {
	for name, body := range map[string]string{
		"site.url":     "[site]\nurl = \"https://exa\u0308mple.org/docs/\"",
		"family.sites": "[site]\nurl = \"https://example.org/docs/\"\n[[family.sites]]\nlabel = \"A\"\nurl = \"https://exa\u0308mple.org/docs/a/\"",
	} {
		_, err := load(t, body)
		if err == nil {
			t.Fatalf("%s: accepted", name)
		}
		if msg := err.Error(); !strings.Contains(msg, "has a host with non-ASCII characters; write the host in its ASCII form") || strings.Contains(msg, "xn--") {
			t.Errorf("%s: error %q, want the advice without an xn-- form", name, msg)
		}
	}
}

func TestValidateRejects(t *testing.T) {
	cf := "[render]\ntarget = \"cloudflare-pages\"\n"
	hybridPages := "[render]\nmode = \"hybrid\"\ntarget = \"cloudflare-pages\"\n"
	hybridWorkers := "[render]\nmode = \"hybrid\"\ntarget = \"cloudflare-workers\"\n"
	sha := strings.Repeat("a", 64)
	cases := []struct{ name, body, want string }{
		{"bad render mode", "[render]\nmode = \"spa\"", "render.mode"},
		{"bad render target", "[render]\ntarget = \"deno\"", "render.target"},
		{"bad search backend", "[search]\nbackend = \"lunr\"", "search.backend"},
		{"bad navigation", "[site]\nnavigation = \"top\"", "site.navigation"},
		{"hidden title without a logo", "[site]\nlogo = { text = false }", "site.logo.text"},
		{"site stylesheet outside the project", "[site]\ncss = [\"../x.css\"]", "site.css"},
		{"site stylesheet that is not css", "[site]\ncss = [\"theme.scss\"]", "site.css"},
		{"git design without a path", "[site]\ndesign = \"git+https://x/r@v1\"", "site.design"},
		{"git design that is not markdown", "[site]\ndesign = \"git+https://x/r@v1#brand\"", "site.design"},
		{"bad deploy provider", "[deploy]\nprovider = \"s3\"", "deploy.provider"},
		{"bad api language", "[[api]]\nlanguage = \"cobol\"\nsrc = \"a\"", "api[0].language"},
		{"api without source", "[[api]]\nlanguage = \"python\"", "api[0].src"},
		{"rust api without src", "[[api]]\nlanguage = \"rust\"", "api[0].src"},
		{"legal keys were renamed", "[legal]\nlicense_page = true", "legal.license_page"},
		{"legal flat license key", "[legal]\nsoftware_license = \"MIT\"", "legal.software_license"},
		{"legal software license is unknown", "[legal.license]\nsoftware = \"MIT OR FOO\"", "legal.license.software"},
		{"legal software license has parentheses", "[legal.license]\nsoftware = \"(MIT OR Apache-2.0)\"", "parentheses"},
		{"legal documentation license is unknown", "[legal.license]\ndocumentation = \"WTFPL\"", "legal.license.documentation"},
		{"legal documentation license is a combination", "[legal.license]\ndocumentation = \"MIT OR Apache-2.0\"", "legal.license.documentation"},
		{"legal file for a license not declared", "[legal.license]\nsoftware = \"MIT\"\n[legal.license.files]\nISC = \"LICENSE-ISC\"", "legal.license.files.ISC"},
		{"legal file outside the project", "[legal.license]\nsoftware = \"MIT\"\n[legal.license.files]\nMIT = \"../LICENSE\"", "legal.license.files.MIT"},
		{"legal file absolute", "[legal.license]\nsoftware = \"MIT\"\n[legal.license.files]\nMIT = \"/etc/LICENSE\"", "legal.license.files.MIT"},
		{"legal contact spans lines", "[legal.cookies]\ncontact = \"a\\nb\"", "legal.cookies.contact"},
		{"legal policy without a contact", "[legal.cookies]\npolicy = true", "legal.cookies.contact"},
		{"crate is replaced by src", "[[api]]\nlanguage = \"rust\"\ncrate = \"a\"", "api[0].crate: replaced by src"},
		{"unlisted site is replaced by unlisted pages", "[site]\nunlisted = true", "site.unlisted: replaced by unlisted: true in a page's front matter"},
		{"unlisted site, even when false", "[site]\nunlisted = false", "site.unlisted: replaced by unlisted: true in a page's front matter"},
		{"unlisted site beside a replaced api key", "[site]\nunlisted = true\n[[api]]\nlanguage = \"rust\"\ncrate = \"a\"", "site.unlisted: replaced by unlisted: true in a page's front matter"},
		{"malformed source", "[[api]]\nlanguage = \"python\"\nsrc = \"pypi:a b@1\"", "api[0].src"},
		{"registry of another language", "[[api]]\nlanguage = \"python\"\nsrc = \"npm:widgets@1.0.0\"", "npm sources hold typescript"},
		{"https for python", "[[api]]\nlanguage = \"python\"\nsrc = \"https://h/a.py\"", "https sources hold openapi"},
		{"remote source without a version", "[[api]]\nlanguage = \"python\"\nsrc = \"pypi:torch\"", "needs a version"},
		{"version in src and versions", "[[api]]\nlanguage = \"python\"\nsrc = \"pypi:torch@2.0\"\nversions = [\"*.*.+\"]", "api[0].versions"},
		{"versions on an https source", "[[api]]\nlanguage = \"openapi\"\nsrc = \"https://h/a.yaml\"\nversions = [\"*.+.+\"]", "api[0].versions"},
		{"branch on a registry", "[[api]]\nlanguage = \"python\"\nsrc = \"pypi:torch\"\nversions = [\"main\"]", "branch"},
		{"bad version pattern", "[[api]]\nlanguage = \"python\"\nsrc = \"a\"\nversions = [\"*.+.*\"]", "api[0].versions"},
		{"duplicate version entry", "[[api]]\nlanguage = \"python\"\nsrc = \"a\"\nversions = [\"main\", \"main\"]", "twice"},
		{"name starting with @", "[[api]]\nlanguage = \"python\"\nsrc = \"a\"\nname = \"@a\"", "api[0].name"},
		{"bad docstring style", "[[api]]\nlanguage = \"python\"\nsrc = \"a\"\ndocstring_style = \"rest\"", "docstring_style"},
		{"docstring style on rust", "[[api]]\nlanguage = \"rust\"\nsrc = \"a\"\ndocstring_style = \"google\"", "only used by python"},
		{"features on python", "[[api]]\nlanguage = \"python\"\nsrc = \"a\"\nfeatures = [\"x\"]", "api[0].features"},
		{"all_features on typescript", "[[api]]\nlanguage = \"typescript\"\nsrc = \"a\"\nall_features = true", "api[0].all_features"},
		{"features with all_features", "[[api]]\nlanguage = \"rust\"\nsrc = \"a\"\nfeatures = [\"x\"]\nall_features = true", "all_features"},
		{"feature name with a comma", "[[api]]\nlanguage = \"rust\"\nsrc = \"a\"\nfeatures = [\"x,y\"]", "feature name"},
		{"tsconfig on python", "[[api]]\nlanguage = \"python\"\nsrc = \"a\"\ntsconfig = \"t.json\"", "api[0].tsconfig"},
		{"entry on rust", "[[api]]\nlanguage = \"rust\"\nsrc = \"a\"\nentry = \"b\"", "api[0].entry"},
		{"python entry that is a dotted module", "[[api]]\nlanguage = \"python\"\nsrc = \"a\"\nentry = \"pkg.sub\"", "importable"},
		{"python entry that is not a module", "[[api]]\nlanguage = \"python\"\nsrc = \"a\"\nentry = \"a-b\"", "importable"},
		{"typescript entry that escapes", "[[api]]\nlanguage = \"typescript\"\nsrc = \"a\"\nentry = \"../x.ts\"", "api[0].entry"},
		{"source_url without a path", "[[api]]\nlanguage = \"python\"\nsrc = \"a\"\nsource_url = \"https://h/x\"", "api[0].source_url"},
		{"source_url with an unknown placeholder", "[[api]]\nlanguage = \"python\"\nsrc = \"a\"\nsource_url = \"https://h/{branch}/{path}\"", "placeholder"},
		{"d1 needs a cloudflare target", "[render]\nmode = \"hybrid\"\ncontent_runtime = \"d1\"\n[deploy]\nd1_database_id = \"x\"", "content_runtime"},
		{"d1 needs a database id", "[render]\nmode = \"hybrid\"\ntarget = \"cloudflare-pages\"\ncontent_runtime = \"d1\"", "d1_database_id"},
		{"static cannot use d1", cf + "content_runtime = \"d1\"\n[deploy]\nd1_database_id = \"x\"", "content_runtime"},
		{"ssr on cloudflare needs d1", cf + "mode = \"ssr\"", "content_runtime"},
		{"og images on a node server", "[render]\nmode = \"ssr\"\nog_images = true", "render.og_images: only for"},
		{"og images on a static site", cf + "og_images = true", "render.og_images: only for"},
		{"image signing secret in the file", "[env]\nNUXT_OG_IMAGE_SECRET = \"x\"", "env.NUXT_OG_IMAGE_SECRET: a secret"},
		{"og images without social cards", cf + "mode = \"hybrid\"\nog_images = true\n[site]\nog_image = { enabled = false }", "site.og_image.enabled"},
		{"content opted out of prerendering on pages without d1", hybridPages + "[render.route_rules]\n\"/guide/**\" = { prerender = false }", "render.route_rules: \"/guide/**\""},
		{"every route opted out on workers without d1", hybridWorkers + "[render.route_rules]\n\"/**\" = { prerender = false }", "render.content_runtime = \"d1\""},
		{"api pages opted out on pages without d1", hybridPages + "[render.route_rules]\n\"/api/**\" = { prerender = false }", "render.route_rules: \"/api/**\""},
		{"a page opted out without a leading slash", hybridPages + "[render.route_rules]\n\"guide\" = { prerender = false }", "render.route_rules: \"guide\""},
		{"unknown route rule key", "[render.route_rules]\n\"/a\" = { heders = { x = \"y\" } }", "render.route_rules.\"/a\": unknown key \"heders\"; the keys are cache, cors, headers, prerender, redirect, ssr, swr"},
		{"route rule key that nitro has but docyard does not pass", "[render.route_rules]\n\"/a\" = { proxy = \"https://x.example\" }", "unknown key \"proxy\""},
		{"unknown key in a cache rule", "[render.route_rules]\n\"/a\" = { cache = { maxAg = 60 } }", "render.route_rules.\"/a\".cache: unknown key \"maxAg\""},
		{"unknown key in a redirect rule", "[render.route_rules]\n\"/a\" = { redirect = { to = \"/b\", status = 301 } }", "render.route_rules.\"/a\".redirect: unknown key \"status\""},
		{"headers that is not a table", "[render.route_rules]\n\"/a\" = { headers = \"x: y\" }", "render.route_rules.\"/a\".headers: must be a table of header names to strings"},
		{"header value that is not a string", "[render.route_rules]\n\"/a\" = { headers = { max-age = 5 } }", "render.route_rules.\"/a\".headers.\"max-age\": must be a string"},
		{"prerender that is not a boolean", "[render.route_rules]\n\"/a\" = { prerender = \"no\" }", "render.route_rules.\"/a\".prerender: must be true or false"},
		{"ssr that is not a boolean", "[render.route_rules]\n\"/a\" = { ssr = 0 }", "render.route_rules.\"/a\".ssr: must be true or false"},
		{"cors that is not a boolean", "[render.route_rules]\n\"/a\" = { cors = \"*\" }", "render.route_rules.\"/a\".cors: must be true or false"},
		{"redirect without a target", "[render.route_rules]\n\"/a\" = { redirect = { statusCode = 301 } }", "render.route_rules.\"/a\".redirect.to: required"},
		{"redirect status that is not a redirect", "[render.route_rules]\n\"/a\" = { redirect = { to = \"/b\", statusCode = 200 } }", "render.route_rules.\"/a\".redirect.statusCode: must be an integer from 300 to 399"},
		{"redirect that is a number", "[render.route_rules]\n\"/a\" = { redirect = 301 }", "render.route_rules.\"/a\".redirect: must be a string or a table"},
		{"cache that is true", "[render.route_rules]\n\"/a\" = { cache = true }", "render.route_rules.\"/a\".cache: must be false or a table"},
		{"cache maxAge that is negative", "[render.route_rules]\n\"/a\" = { cache = { maxAge = -1 } }", "render.route_rules.\"/a\".cache.maxAge: must be a whole number of seconds, 0 or more"},
		{"cache maxAge that is a string", "[render.route_rules]\n\"/a\" = { cache = { maxAge = \"1h\" } }", "render.route_rules.\"/a\".cache.maxAge: must be a whole number of seconds, 0 or more"},
		{"cache swr that is a number", "[render.route_rules]\n\"/a\" = { cache = { swr = 5 } }", "render.route_rules.\"/a\".cache.swr: must be true or false"},
		{"cache varies that is not a list of strings", "[render.route_rules]\n\"/a\" = { cache = { varies = [1] } }", "render.route_rules.\"/a\".cache.varies: must be a list of strings"},
		{"swr that is a string", "[render.route_rules]\n\"/a\" = { swr = \"60\" }", "render.route_rules.\"/a\".swr: must be true, false, or a whole number of seconds"},
		{"isr", "[render.route_rules]\n\"/a\" = { isr = 600 }", "render.route_rules.\"/a\".isr: has no effect on a Node or Cloudflare target"},
		{"route rule that is not a table", "[render.route_rules]\n\"/a\" = 1", "render.route_rules.\"/a\": must be a table"},
		{"ssr cannot use pagefind", "[render]\nmode = \"ssr\"\n[search]\nbackend = \"pagefind\"", "pagefind"},
		{"deploy provider must match target", "[render]\nmode = \"hybrid\"\ntarget = \"node\"\n[deploy]\nprovider = \"cloudflare-pages\"\nproject_name = \"p\"", "deploy.provider"},
		{"github pages is static only", "[render]\nmode = \"ssr\"\n[deploy]\nprovider = \"github-pages\"", "static"},
		{"cloudflare needs a project name", "[deploy]\nprovider = \"cloudflare-pages\"", "project_name"},
		{"another repository needs a branch", "[deploy]\nprovider = \"github-pages\"\nrepository = \"o/r\"", "deploy.branch"},
		{"keep needs a repository", "[deploy]\nprovider = \"github-pages\"\nkeep = [\"demo\"]", "deploy.keep"},
		{"keep must stay inside", "[deploy]\nprovider = \"github-pages\"\nrepository = \"o/r\"\nbranch = \"main\"\nkeep = [\"../x\"]", "deploy.keep"},
		{"publish path must stay inside", "[deploy]\nprovider = \"github-pages\"\nrepository = \"o/r\"\nbranch = \"main\"\npath = \"/abs\"", "deploy.path"},
		{"empty index path", "[python]\nindex_path = \"\"\npackages = [{name=\"a\", src=\".\"}]", "python.index_path"},
		{"traversing index path", "[python]\nindex_path = \"../x\"\npackages = [{name=\"a\", src=\".\"}]", "python.index_path"},
		{"traversing package index path", "[python]\npackages = [{name=\"a\", src=\".\", index_path=\"a/../..\"}]", "index_path"},
		{"package with src and prebuilt", "[python]\npackages = [{name=\"a\", src=\".\", prebuilt=[{filename=\"f\", url=\"u\", sha256=\"" + sha + "\"}]}]", "exactly one"},
		{"package with neither", "[python]\npackages = [{name=\"a\"}]", "exactly one"},
		{"sri hash", "[python]\npackages = [{name=\"a\", prebuilt=[{filename=\"f\", url=\"u\", sha256=\"sha256-abc=\"}]}]", "sha256"},
		{"absolute output", "[site]\noutput = \"/tmp/x\"", "site.output"},
		{"output outside the project", "[site]\noutput = \"../x\"", "site.output"},
		{"output is the project", "[site]\noutput = \".\"", "site.output"},
		{"output contains content", "[site]\ncontent = \"docs/pages\"\noutput = \"docs\"", "site.output"},
		{"output contains assets", "[site]\nassets = \"web/public\"\noutput = \"web\"", "site.output"},
		{"output is inside the workspace", "[site]\noutput = \".docyard/site\"", "site.output"},
		{"content outside the project", "[site]\ncontent = \"../docs\"", "site.content"},
		{"reserved env key", "[env]\nDOCYARD_RENDER_MODE = \"ssr\"", "DOCYARD_RENDER_MODE"},
		{"reserved file names", "[env]\nDOCYARD_FILE_NAMES = \"windows\"", "env.DOCYARD_FILE_NAMES: set by the command line"},
		{"reserved env key that unlists every page", "[env]\nDOCYARD_UNLISTED = \"1\"", "env.DOCYARD_UNLISTED: set by the command line"},
		{"reserved env key that turns the sitemap on", "[env]\nDOCYARD_SITEMAP = \"1\"", "env.DOCYARD_SITEMAP: set by the command line"},
		{"reserved env key that names the family's sitemaps", "[env]\nDOCYARD_SITEMAP_INDEX = \"[]\"", "env.DOCYARD_SITEMAP_INDEX: set by the command line"},
		{"reserved env key that links the family's LLM files", "[env]\nDOCYARD_FAMILY_LLMS = \"[]\"", "env.DOCYARD_FAMILY_LLMS: set by the command line"},
		{"reserved env key that turns the Markdown pages on", "[env]\nDOCYARD_MARKDOWN_PAGES = \"1\"", "env.DOCYARD_MARKDOWN_PAGES: set by the command line"},
		{"reserved env key that turns the LLM files on", "[env]\nDOCYARD_LLMS = \"1\"", "env.DOCYARD_LLMS: set by the command line"},
		{"reserved env key that turns the page actions on", "[env]\nDOCYARD_PAGE_ACTIONS = \"1\"", "env.DOCYARD_PAGE_ACTIONS: set by the command line"},
		{"bad version granularity", "[versions]\ngranularity = \"week\"", "versions.granularity"},
		{"bad version filter", "[versions]\nfilter = \"(\"", "versions.filter"},
		{"port out of range", "[dev]\nport = 70000", "dev.port"},
		{"url without scheme", "[site]\nurl = \"example.com/docs\"", "site.url"},
		{"url with user information", "[site]\nurl = \"https://me@example.org/docs/\"", "site.url: \"https://me@example.org/docs/\" holds user information; write the site's address without it"},
		{"url with a query", "[site]\nurl = \"https://example.org/docs/?q=1\"", "site.url: \"https://example.org/docs/?q=1\" holds a query or a fragment"},
		{"url with an empty query", "[site]\nurl = \"https://example.org/docs/?\"", "site.url: \"https://example.org/docs/?\" holds a query or a fragment"},
		{"url with a fragment", "[site]\nurl = \"https://example.org/docs/#top\"", "site.url: \"https://example.org/docs/#top\" holds a query or a fragment"},
		{"url with an encoded slash", "[site]\nurl = \"https://example.org/a%2Fb/\"", "site.url: \"https://example.org/a%2Fb/\" holds a backslash, an encoded slash, or an encoded dot segment; write the path with \"/\" and plain segments"},
		{"url with a lower-case encoded slash", "[site]\nurl = \"https://example.org/a%2fb/\"", "site.url: \"https://example.org/a%2fb/\" holds a backslash, an encoded slash, or an encoded dot segment; write the path with \"/\" and plain segments"},
		{"url with a backslash", "[site]\nurl = \"https://example.org/a\\\\b/\"", "site.url: \"https://example.org/a\\\\b/\" holds a backslash, an encoded slash, or an encoded dot segment"},
		{"url with an encoded backslash", "[site]\nurl = \"https://example.org/a%5Cb/\"", "site.url: \"https://example.org/a%5Cb/\" holds a backslash, an encoded slash, or an encoded dot segment"},
		{"url with a lower-case encoded backslash", "[site]\nurl = \"https://example.org/a%5cb/\"", "site.url: \"https://example.org/a%5cb/\" holds a backslash, an encoded slash, or an encoded dot segment"},
		{"url with an encoded dot segment", "[site]\nurl = \"https://example.org/%2e%2e/b/\"", "site.url: \"https://example.org/%2e%2e/b/\" holds a backslash, an encoded slash, or an encoded dot segment"},
		{"url with a half-encoded dot segment", "[site]\nurl = \"https://example.org/.%2E/b/\"", "site.url: \"https://example.org/.%2E/b/\" holds a backslash, an encoded slash, or an encoded dot segment"},
		{"url with a non-ASCII host", "[site]\nurl = \"https://Exämple.org/docs/\"", "site.url: \"https://Exämple.org/docs/\" has a host with non-ASCII characters; write the host in its ASCII form, xn--exmple-cua.org"},
		{"url with a percent-encoded non-ASCII host", "[site]\nurl = \"https://ex%C3%A4mple.org:8443/\"", "site.url: \"https://ex%C3%A4mple.org:8443/\" has a host with non-ASCII characters; write the host in its ASCII form, xn--exmple-cua.org"},
		{"nuxt project outside", "[site]\nnuxt_project = \"..\"", "site.nuxt_project"},
		// Nitro writes these itself; replacing them would delete the build.
		{"output over nitro's", "[site]\nnuxt_project = \".\"\noutput = \".output/public\"", "site.output"},
		{"output over a nested app's nitro tree", "[site]\nnuxt_project = \"web\"\noutput = \"web/.output\"", "site.output"},
		{"output over the pages bundle", "[site]\nnuxt_project = \".\"\n[render]\nmode = \"hybrid\"\ntarget = \"cloudflare-pages\"", "site.output"},
		// [family]
		{"empty family", familySite + "[family]\n", "family: set root (a member) or [[family.sites]] or [family.bar] (a root)"},
		{"family with only a switcher turned off", familySite + "[family]\nswitcher = false", "family: set root (a member) or [[family.sites]] or [family.bar] (a root)"},
		{"member that lists sites", familySite + familyMember + "[[family.sites]]\nlabel = \"A\"\nurl = \"https://docs.khws.io/a/\"", "family.root and family.sites: a member lists no sites; its root does"},
		{"root that is a path", familySite + "[family]\nroot = \"../root\"", "family.root"},
		{"root that is a registry package", familySite + "[family]\nroot = \"pypi:torch@2.0\"", "family.root"},
		{"root that does not parse", familySite + "[family]\nroot = \"git+\"", "family.root"},
		{"switcher of a root without sites", familySite + "[family]\nswitcher = true\n[family.bar]\nmark = \"X\"", "family.switcher: the menu needs [[family.sites]]"},
		{"switcher turned on by a member", familySite + familyMember + "switcher = true", "family.switcher: a member can only turn the inherited menu off (switcher = false)"},
		{"member with an empty bar", familySite + familyMember + "[family.bar]\nlinks = []", "family.bar: a member's bar replaces the contents of the inherited one, which cannot be removed; give it a mark, a label, or links"},
		{"member with a bare bar table", familySite + familyMember + "[family.bar]\n", "family.bar: a member's bar replaces"},
		{"member without site.url", "[family]\nroot = \"git+https://github.com/o/o.github.io\"", "site.url: a family site needs its address"},
		{"root without site.url", "[[family.sites]]\nlabel = \"A\"\nurl = \"https://docs.khws.io/a/\"", "site.url: a family site needs its address"},
		{"family root with an application of its own", familySite + "nuxt_project = \"web\"\n[[family.sites]]\nlabel = \"A\"\nurl = \"https://docs.khws.io/a/\"", "family: needs the managed application; an application of the project's own sets its header itself"},
		{"family with an application of its own", familySite + "nuxt_project = \"web\"\n" + familyMember, "family: needs the managed application; an application of the project's own sets its header itself"},
		{"root with a git design", "[site]\nurl = \"https://docs.khws.io\"\ndesign = \"git+https://x/r@v1#brand/DESIGN.md\"\n[family.bar]\nmark = \"X\"", "site.design: a family root keeps its design in its own repository"},
		{"site without a label", familySite + "[[family.sites]]\nurl = \"https://docs.khws.io/a/\"", "family.sites[0].label: required"},
		{"site without an address", familySite + "[[family.sites]]\nlabel = \"A\"", "family.sites[0].url: required"},
		{"site with a relative address", familySite + "[[family.sites]]\nlabel = \"A\"\nurl = \"/a/\"", "family.sites[0].url"},
		{"site with another scheme", familySite + "[[family.sites]]\nlabel = \"A\"\nurl = \"ftp://docs.khws.io/a/\"", "family.sites[0].url"},
		{"site on another host", familySite + "[[family.sites]]\nlabel = \"A\"\nurl = \"https://khws.io/a/\"", "family.sites[0].url: \"https://khws.io/a/\" is not on the origin of site.url"},
		{"site on another scheme of the host", familySite + "[[family.sites]]\nlabel = \"A\"\nurl = \"http://docs.khws.io/a/\"", "is not on the origin of site.url"},
		{"site at the root's own address", familySite + "[[family.sites]]\nlabel = \"A\"\nurl = \"https://docs.khws.io\"", "family.sites[0].url: \"https://docs.khws.io\" must lie below the path of site.url"},
		{"site above the root's path", "[site]\nurl = \"https://docs.khws.io/docs/\"\n[[family.sites]]\nlabel = \"A\"\nurl = \"https://docs.khws.io/a/\"", "must lie below the path of site.url"},
		{"site beside the root's path", "[site]\nurl = \"https://docs.khws.io/docs\"\n[[family.sites]]\nlabel = \"A\"\nurl = \"https://docs.khws.io/docs-b/\"", "must lie below the path of site.url"},
		{"site address twice, once without the slash", familySite + "[[family.sites]]\nlabel = \"A\"\nurl = \"https://docs.khws.io/a/\"\n[[family.sites]]\nlabel = \"B\"\nurl = \"https://docs.khws.io/a\"", "family.sites[1].url: \"https://docs.khws.io/a\" is the address of family.sites[0] too"},
		{"site below the root's path only before its dot segments", "[site]\nurl = \"https://docs.khws.io/docs/\"\n[[family.sites]]\nlabel = \"A\"\nurl = \"https://docs.khws.io/docs/../other/\"", "family.sites[0].url: \"https://docs.khws.io/docs/../other/\" must lie below the path of site.url"},
		{"site at the root's address with a doubled slash", "[site]\nurl = \"https://docs.khws.io/docs/\"\n[[family.sites]]\nlabel = \"A\"\nurl = \"https://docs.khws.io/docs//\"", "must lie below the path of site.url"},
		{"site address twice, once with the default port", familySite + "[[family.sites]]\nlabel = \"A\"\nurl = \"https://docs.khws.io/a/\"\n[[family.sites]]\nlabel = \"B\"\nurl = \"https://docs.khws.io:443/a/\"", "family.sites[1].url: \"https://docs.khws.io:443/a/\" is the address of family.sites[0] too"},
		{"site address with user information", familySite + "[[family.sites]]\nlabel = \"A\"\nurl = \"https://me@docs.khws.io/a/\"", "family.sites[0].url: \"https://me@docs.khws.io/a/\" holds user information, a query, or a fragment; write the site's address alone"},
		{"site address with a query", familySite + "[[family.sites]]\nlabel = \"A\"\nurl = \"https://docs.khws.io/a/?q=1\"", "family.sites[0].url: \"https://docs.khws.io/a/?q=1\" holds user information, a query, or a fragment"},
		{"site address with an empty query", familySite + "[[family.sites]]\nlabel = \"A\"\nurl = \"https://docs.khws.io/a/?\"", "family.sites[0].url: \"https://docs.khws.io/a/?\" holds user information, a query, or a fragment"},
		{"site address with a fragment", familySite + "[[family.sites]]\nlabel = \"A\"\nurl = \"https://docs.khws.io/a/#top\"", "family.sites[0].url: \"https://docs.khws.io/a/#top\" holds user information, a query, or a fragment"},
		{"site address with a backslash", "[site]\nurl = \"https://docs.khws.io/docs/\"\n[[family.sites]]\nlabel = \"A\"\nurl = \"https://docs.khws.io/docs/..\\\\other/\"", "family.sites[0].url: \"https://docs.khws.io/docs/..\\\\other/\" holds a backslash, an encoded slash, or an encoded dot segment"},
		{"site address with an encoded backslash", "[site]\nurl = \"https://docs.khws.io/docs/\"\n[[family.sites]]\nlabel = \"A\"\nurl = \"https://docs.khws.io/docs/..%5Cother/\"", "family.sites[0].url: \"https://docs.khws.io/docs/..%5Cother/\" holds a backslash, an encoded slash, or an encoded dot segment"},
		{"site address with a lower-case encoded backslash", "[site]\nurl = \"https://docs.khws.io/docs/\"\n[[family.sites]]\nlabel = \"A\"\nurl = \"https://docs.khws.io/docs/..%5cother/\"", "family.sites[0].url: \"https://docs.khws.io/docs/..%5cother/\" holds a backslash, an encoded slash, or an encoded dot segment"},
		{"site address with an encoded slash", "[site]\nurl = \"https://docs.khws.io/docs/\"\n[[family.sites]]\nlabel = \"A\"\nurl = \"https://docs.khws.io/docs/a%2Fb/\"", "family.sites[0].url: \"https://docs.khws.io/docs/a%2Fb/\" holds a backslash, an encoded slash, or an encoded dot segment"},
		{"site address with a lower-case encoded slash", "[site]\nurl = \"https://docs.khws.io/docs/\"\n[[family.sites]]\nlabel = \"A\"\nurl = \"https://docs.khws.io/docs/a%2fb/\"", "family.sites[0].url: \"https://docs.khws.io/docs/a%2fb/\" holds a backslash, an encoded slash, or an encoded dot segment"},
		{"site address with an encoded dot segment", "[site]\nurl = \"https://docs.khws.io/docs/\"\n[[family.sites]]\nlabel = \"A\"\nurl = \"https://docs.khws.io/docs/%2e%2e/other/\"", "family.sites[0].url: \"https://docs.khws.io/docs/%2e%2e/other/\" holds a backslash, an encoded slash, or an encoded dot segment"},
		{"site address with a half-encoded dot segment", "[site]\nurl = \"https://docs.khws.io/docs/\"\n[[family.sites]]\nlabel = \"A\"\nurl = \"https://docs.khws.io/docs/.%2E/other/\"", "family.sites[0].url: \"https://docs.khws.io/docs/.%2E/other/\" holds a backslash, an encoded slash, or an encoded dot segment"},
		{"site address with an encoded single dot", "[site]\nurl = \"https://docs.khws.io/docs/\"\n[[family.sites]]\nlabel = \"A\"\nurl = \"https://docs.khws.io/docs/%2e/a/\"", "family.sites[0].url: \"https://docs.khws.io/docs/%2e/a/\" holds a backslash, an encoded slash, or an encoded dot segment"},
		{"site address with a non-ASCII host", "[site]\nurl = \"https://xn--dcs-gna.khws.io/docs/\"\n[[family.sites]]\nlabel = \"A\"\nurl = \"https://dócs.khws.io/docs/a/\"", "family.sites[0].url: \"https://dócs.khws.io/docs/a/\" has a host with non-ASCII characters; write the host in its ASCII form, xn--dcs-gna.khws.io"},
		{"site address with a percent-encoded non-ASCII host", "[site]\nurl = \"https://xn--dcs-gna.khws.io/docs/\"\n[[family.sites]]\nlabel = \"A\"\nurl = \"https://d%C3%B3cs.khws.io/docs/a/\"", "family.sites[0].url: \"https://d%C3%B3cs.khws.io/docs/a/\" has a host with non-ASCII characters; write the host in its ASCII form, xn--dcs-gna.khws.io"},
		{"site sitemap flag that is not a boolean", familySite + "[[family.sites]]\nlabel = \"A\"\nurl = \"https://docs.khws.io/a/\"\nsitemap = \"no\"", "family.sites.sitemap"},
		{"site llms flag that is not a boolean", familySite + "[[family.sites]]\nlabel = \"A\"\nurl = \"https://docs.khws.io/a/\"\nllms = \"no\"", "family.sites.llms"},
		{"site icon without the prefix", familySite + "[[family.sites]]\nlabel = \"A\"\nurl = \"https://docs.khws.io/a/\"\nicon = \"lucide-braces\"", "family.sites[0].icon"},
		{"bar link without a label", familySite + "[family.bar]\nlinks = [{ to = \"https://khws.io/\" }]", "family.bar.links[0].label: required"},
		{"bar link without a target", familySite + "[family.bar]\nlinks = [{ label = \"Profile\" }]", "family.bar.links[0].to: required"},
		// A member's browser refuses a sites.json whose bar breaks these
		// rules, and a relative link would resolve below each member's path.
		{"bar link that is relative", familySite + "[family.bar]\nlinks = [{ label = \"About\", to = \"/about/\" }]", "family.bar.links[0].to: \"/about/\" is not an absolute http or https address; write the full address, such as https://docs.khws.io/about/"},
		{"bar link without a scheme", familySite + "[family.bar]\nlinks = [{ label = \"About\", to = \"//docs.khws.io/about/\" }]", "family.bar.links[0].to: \"//docs.khws.io/about/\" is not an absolute http or https address"},
		{"bar link to a mail address", familySite + "[family.bar]\nlinks = [{ label = \"Mail\", to = \"mailto:a@khws.io\" }]", "family.bar.links[0].to: \"mailto:a@khws.io\" is not an absolute http or https address"},
		{"bar link with a port a browser refuses", familySite + "[family.bar]\nlinks = [{ label = \"X\", to = \"https://khws.io:99999/\" }]", "family.bar.links[0].to: \"https://khws.io:99999/\" is not an absolute http or https address"},
		{"bar link with a script scheme", familySite + "[family.bar]\nlinks = [{ label = \"X\", to = \"JavaScript:alert(1)\" }]", "family.bar.links[0].to: \"JavaScript:alert(1)\" runs script; write the full http or https address of a page"},
		{"bar link with a data address", familySite + "[family.bar]\nlinks = [{ label = \"X\", to = \"data:text/html,x\" }]", "family.bar.links[0].to: \"data:text/html,x\" runs script"},
		{"bar link twice", familySite + "[family.bar]\nlinks = [{ label = \"Home\", to = \"https://khws.io/\" }, { label = \"Docs\", to = \"https://khws.io/\" }]", "family.bar.links[1].to: \"https://khws.io/\" is the address of family.bar.links[0] too; give each link its own address"},
		{"bar link to a member the bar lists", familySite + "[family.bar]\nsites = true\nlinks = [{ label = \"Laco\", to = \"https://docs.khws.io/laco/\" }]\n[[family.sites]]\nlabel = \"Laco\"\nurl = \"https://docs.khws.io/laco/\"", "family.bar.links[0].to: \"https://docs.khws.io/laco/\" is the address of family.sites[0], which family.bar.sites = true lists in the bar too; remove the link or set sites = false"},
		{"member that lists the sites in its bar", familySite + familyMember + "[family.bar]\nmark = \"X\"\nsites = true", "family.bar.sites: a key of the root (git+https://github.com/o/o.github.io), whose bar lists the members; a member's own bar shows only its own links, so remove the key"},
		{"member that sets the bar's sites to false", familySite + familyMember + "[family.bar]\nmark = \"X\"\nsites = false", "family.bar.sites: a key of the root (git+https://github.com/o/o.github.io)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := load(t, c.body)
			if err == nil {
				t.Fatalf("accepted:\n%s", c.body)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Errorf("error %q does not mention %q", err, c.want)
			}
		})
	}
}

func TestAPIOptionsAreRead(t *testing.T) {
	cfg, err := load(t, `
[[api]]
language = "python"
src = "src"
entry = "pkg"
docstring_style = "numpy"
source_url = "https://h/{rev}/{path}"

[[api]]
language = "python"
src = "other"

[[api]]
language = "rust"
src = "c"
features = ["a", "b"]
`)
	if err != nil {
		t.Fatal(err)
	}
	py, plain, rs := cfg.APIs[0], cfg.APIs[1], cfg.APIs[2]
	if py.Entry != "pkg" || py.Style() != "numpy" || py.SourceURL != "https://h/{rev}/{path}" {
		t.Errorf("python options not read: %+v", py)
	}
	if plain.Style() != "auto" {
		t.Errorf("default docstring style: got %q, want auto", plain.Style())
	}
	if len(rs.Features) != 2 || rs.Features[1] != "b" {
		t.Errorf("features not read: %+v", rs)
	}
}

func TestValidateAccepts(t *testing.T) {
	sha := strings.Repeat("A1", 32)
	cases := map[string]string{
		"output beside content": "[site]\ncontent = \"docs\"\noutput = \"docs/dist\"",
		"every api option": "[[api]]\nlanguage = \"python\"\nsrc = \"a\"\nentry = \"pkg\"\ndocstring_style = \"google\"\nsource_url = \"https://h/{rev}/{path}#L{line}\"\n" +
			"[[api]]\nlanguage = \"rust\"\nsrc = \"c\"\nfeatures = [\"a\", \"b\"]\n" +
			"[[api]]\nlanguage = \"typescript\"\nsrc = \"s\"\nentry = \"src/index.ts\"\ntsconfig = \"../tsconfig.json\"\n" +
			"[[api]]\nlanguage = \"rust\"\nsrc = \"d\"\nall_features = true",
		"nuxt app at the root":       "[site]\nnuxt_project = \".\"",
		"sitemap off":                "[site]\nsitemap = false",
		"git design":                 "[site]\ndesign = \"git+https://x/r@v1#brand/DESIGN.md\"",
		"markdown pages off":         "[site]\nmarkdown_pages = false",
		"llms off":                   "[site]\nllms = false",
		"page actions off":           "[site]\npage_actions = false",
		"logo without the title":     "[site]\nlogo = { dark = \"/d.svg\", text = false }",
		"legal license declarations": "[legal.license]\nsoftware = \"MIT AND Apache-2.0\"\ndocumentation = \"CC0-1.0\"\n[legal.cookies]\ncontact = \"privacy@example.org\"",
		"remote sources": "[[api]]\nlanguage = \"python\"\nsrc = \"pypi:torchmatch@1.4.2\"\n" +
			"[[api]]\nlanguage = \"typescript\"\nsrc = \"npm:@acme/widgets\"\nversions = [\"*.+.+\", \"2.1.0\"]\n" +
			"[[api]]\nlanguage = \"rust\"\nsrc = \"git+https://github.com/org/repo@v2.0.0#crates/core\"\n" +
			"[[api]]\nlanguage = \"openapi\"\nsrc = \"https://example.com/pets.yaml\"\n" +
			"[[api]]\nlanguage = \"python\"\nname = \"local\"\nsrc = \"src/local\"\nversions = [\"v*.*.+\", \"main\", \"release/2.x\"]",
		"nested app, output inside it":               "[site]\nnuxt_project = \"web\"\noutput = \"web/dist\"",
		"ssr on cloudflare with d1":                  "[render]\nmode = \"ssr\"\ntarget = \"cloudflare-workers\"\ncontent_runtime = \"d1\"\n[deploy]\nd1_database_id = \"x\"",
		"static on a cloudflare host":                "[deploy]\nprovider = \"cloudflare-pages\"\nproject_name = \"p\"",
		"og images on cloudflare":                    "[render]\nmode = \"hybrid\"\ntarget = \"cloudflare-workers\"\nog_images = true",
		"content opted out of prerendering on node":  "[render]\nmode = \"hybrid\"\n[render.route_rules]\n\"/guide/**\" = { prerender = false }",
		"content opted out of prerendering with d1":  "[render]\nmode = \"hybrid\"\ntarget = \"cloudflare-pages\"\ncontent_runtime = \"d1\"\n[render.route_rules]\n\"/guide/**\" = { prerender = false }\n[deploy]\nd1_database_id = \"x\"",
		"prerendering turned on without d1":          "[render]\nmode = \"hybrid\"\ntarget = \"cloudflare-workers\"\n[render.route_rules]\n\"/extra/**\" = { prerender = true }\n\"/guide/**\" = { ssr = false }",
		"internal route opted out of a static build": "[render.route_rules]\n\"/_og/**\" = { prerender = false }",
		"prerendering turned on in a static build":   "[render]\nmode = \"static\"\n[render.route_rules]\n\"/extra/**\" = { prerender = true }",
		"internal route opted out without d1":        "[render]\nmode = \"hybrid\"\ntarget = \"cloudflare-pages\"\n[render.route_rules]\n\"/_og/**\" = { prerender = false }\n\"/__nuxt_content/**\" = { prerender = false }",
		"nested route rule values": "[render]\nmode = \"hybrid\"\n[render.route_rules]\n" +
			"\"/assets/**\" = { headers = { cache-control = \"public, max-age=31536000, immutable\", x-robots-tag = \"noindex\" } }\n" +
			"\"/old/**\" = { redirect = { to = \"/new\", statusCode = 301 } }\n" +
			"\"/go\" = { redirect = \"/new\" }\n" +
			"\"/feed.xml\" = { cache = { maxAge = 3600, staleMaxAge = 60, swr = true, base = \"feeds\", name = \"feed\", group = \"g\", varies = [\"accept\"], headersOnly = true } }\n" +
			"\"/api/**\" = { cache = false, cors = true, ssr = false }\n" +
			"\"/a\" = { swr = 60 }\n\"/b\" = { swr = true }",
		"push to another repository":   "[deploy]\nprovider = \"github-pages\"\nrepository = \"o/r\"\nbranch = \"main\"\nkeep = [\"demo/\"]",
		"publish into a subdirectory":  "[deploy]\nprovider = \"github-pages\"\nrepository = \"o/r\"\nbranch = \"main\"\npath = \"demo\"",
		"prebuilt with uppercase hash": "[python]\npackages = [{name=\"a\", index_path=\"cu128\", prebuilt=[{filename=\"f\", url=\"u\", sha256=\"" + sha + "\"}]}]",
		"a family root": "[site]\nurl = \"https://docs.khws.io\"\n[family]\nswitcher = true\n" +
			"[family.bar]\nmark = \"KHWS.IO\"\nlinks = [{ label = \"Profile\", to = \"https://khws.io/\" }]\n" +
			"[[family.sites]]\nlabel = \"Laco\"\nurl = \"https://docs.khws.io/laco/\"\ndescription = \"Configuration.\"\nicon = \"i-lucide-braces\"\nsitemap = false\nllms = false\n" +
			"[[family.sites]]\nlabel = \"Deformops\"\nurl = \"https://docs.khws.io/deformops\"\nllms = true",
		"a family member":                   "[site]\nurl = \"https://tue-p8n.github.io/deformops\"\n" + familyMember,
		"a member with a git root revision": "[site]\nurl = \"https://x.example/m/\"\n[family]\nroot = \"git+https://github.com/o/o.github.io@v1#site\"",
		"a member with its own git design":  "[site]\nurl = \"https://x.example/m/\"\ndesign = \"git+https://x/r@v1#brand/DESIGN.md\"\n" + familyMember,
		"a member with the menu off and its own bar": "[site]\nurl = \"https://x.example/m/\"\n[family]\nroot = \"git+https://github.com/o/o.github.io\"\nswitcher = false\n" +
			"[family.bar]\nlabel = \"Projects\"",
		"a root with a bar and no sites":       "[site]\nurl = \"https://x.example/\"\n[family.bar]\nmark = \"P8N\"\nlabel = \"documentation\"\nsites = true",
		"a family on an ASCII-encoded host":    "[site]\nurl = \"https://xn--exmple-cua.org/\"\n[[family.sites]]\nlabel = \"A\"\nurl = \"https://xn--exmple-cua.org/a/\"",
		"a root with a path and members below": "[site]\nurl = \"https://x.example/docs\"\n[[family.sites]]\nlabel = \"A\"\nurl = \"https://X.example/docs/a\"",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := load(t, body); err != nil {
				t.Errorf("rejected: %v", err)
			}
		})
	}
}

func TestBasePath(t *testing.T) {
	for url, want := range map[string]string{
		"":                               "/",
		"https://example.org":            "/",
		"https://example.org/":           "/",
		"https://example.github.io/demo": "/demo/",
		"https://example.github.io/a/b/": "/a/b/",
	} {
		if got := (config.Site{URL: url}).BasePath(); got != want {
			t.Errorf("BasePath(%q) = %q, want %q", url, got, want)
		}
	}
}

func TestFindWalksUpAndAcceptsBothNames(t *testing.T) {
	for _, name := range []string{"docyard.toml", ".docyard.toml"} {
		root := t.TempDir()
		want := write(t, root, name, "")
		deep := filepath.Join(root, "a", "b")
		if err := os.MkdirAll(deep, 0o755); err != nil {
			t.Fatal(err)
		}
		got, err := config.Find(deep)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got != want {
			t.Errorf("Find = %q, want %q", got, want)
		}
	}
}

func TestFindRejectsBothNames(t *testing.T) {
	root := t.TempDir()
	write(t, root, "docyard.toml", "")
	write(t, root, ".docyard.toml", "")
	_, err := config.Find(root)
	if err == nil || !strings.Contains(err.Error(), "both") {
		t.Fatalf("want an error about both files, got %v", err)
	}
	if errors.Is(err, config.ErrNotFound) {
		t.Errorf("two files are a conflict, not a missing file: %v", err)
	}
}

func TestFindReportsAMissingFileAsErrNotFound(t *testing.T) {
	_, err := config.Find(t.TempDir())
	if !errors.Is(err, config.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if !strings.Contains(err.Error(), "docyard.toml not found (searched up from") {
		t.Errorf("message changed: %v", err)
	}
}

func TestResolve(t *testing.T) {
	project := t.TempDir()
	write(t, project, "docyard.toml", "[site]\ntitle = \"found\"\n")
	generated := write(t, t.TempDir(), "settings.toml", "[site]\ntitle = \"generated\"\n")

	t.Run("discovered file sets the root", func(t *testing.T) {
		p, err := config.Resolve(config.Source{Dir: project})
		if err != nil {
			t.Fatal(err)
		}
		if p.Root != project || p.Config.Site.Title != "found" {
			t.Errorf("got root %q title %q", p.Root, p.Config.Site.Title)
		}
	})
	t.Run("explicit file sets the root to its directory", func(t *testing.T) {
		p, err := config.Resolve(config.Source{ConfigPath: generated, Dir: project})
		if err != nil {
			t.Fatal(err)
		}
		if p.Root != filepath.Dir(generated) || p.Config.Site.Title != "generated" {
			t.Errorf("got root %q title %q", p.Root, p.Config.Site.Title)
		}
	})
	// A generated settings file lives in the Nix store while its paths refer
	// to the project, so the two are set separately.
	t.Run("explicit root is kept apart from the file", func(t *testing.T) {
		p, err := config.Resolve(config.Source{ConfigPath: generated, Root: project, Dir: t.TempDir()})
		if err != nil {
			t.Fatal(err)
		}
		if p.Root != project || p.ConfigPath != generated {
			t.Errorf("got root %q config %q", p.Root, p.ConfigPath)
		}
	})
	t.Run("explicit root alone finds its file", func(t *testing.T) {
		p, err := config.Resolve(config.Source{Root: project, Dir: t.TempDir()})
		if err != nil {
			t.Fatal(err)
		}
		if p.Config.Site.Title != "found" {
			t.Errorf("title %q", p.Config.Site.Title)
		}
	})
	t.Run("no file", func(t *testing.T) {
		_, err := config.Resolve(config.Source{Dir: t.TempDir()})
		if err == nil || !strings.Contains(err.Error(), "docyard.toml") {
			t.Fatalf("want a not-found error, got %v", err)
		}
	})
}

func TestExtractStrictOption(t *testing.T) {
	cfg, err := load(t, "")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Extract.Strict {
		t.Error("extract.strict should be off by default")
	}
	cfg, err = load(t, "[extract]\nstrict = true\n")
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Extract.Strict {
		t.Error("extract.strict = true was not read")
	}
	if _, err := load(t, "[extract]\nstrictly = true\n"); err == nil || !strings.Contains(err.Error(), "extract.strictly") {
		t.Errorf("an unknown key in [extract] must be rejected, got %v", err)
	}
}

func TestLegalDefaultsAndOptions(t *testing.T) {
	cfg, err := load(t, "")
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Legal.License.Page || cfg.Legal.Cookies.Policy || cfg.Legal.Cookies.Contact != "" ||
		cfg.Legal.License.Software != "" || cfg.Legal.License.Documentation != "" || len(cfg.Legal.License.Files) != 0 {
		t.Errorf("defaults: %+v, want the license page on and everything else empty or off", cfg.Legal)
	}
	cfg, err = load(t, `
[legal.license]
software = "MIT OR Apache-2.0"
documentation = "CC-BY-4.0"

[legal.license.files]
MIT = "legal/MIT.txt"
"Apache-2.0" = "LICENSE-APACHE"

[legal.cookies]
policy = true
contact = "privacy@example.org"
`)
	if err != nil {
		t.Fatal(err)
	}
	l := cfg.Legal
	if !l.License.Page || l.License.Software != "MIT OR Apache-2.0" || l.License.Documentation != "CC-BY-4.0" ||
		l.License.Files["MIT"] != "legal/MIT.txt" || l.License.Files["Apache-2.0"] != "LICENSE-APACHE" ||
		!l.Cookies.Policy || l.Cookies.Contact != "privacy@example.org" {
		t.Errorf("options not read: %+v", l)
	}
	cfg, err = load(t, "[legal.license]\npage = false\n")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Legal.License.Page {
		t.Error("page = false must turn the license page off")
	}
}

func TestFamilyIsRead(t *testing.T) {
	cfg, err := load(t, "[site]\nurl = \"https://docs.khws.io\"\n[family]\nswitcher = true\n"+
		"[family.bar]\nmark = \"M\"\nlabel = \"L\"\nsites = true\nlinks = [{ label = \"Profile\", to = \"https://khws.io/\" }]\n"+
		"[[family.sites]]\nlabel = \"Laco\"\nurl = \"https://docs.khws.io/laco/\"\ndescription = \"D\"\nicon = \"i-lucide-braces\"\n"+
		"[[family.sites]]\nlabel = \"Other\"\nurl = \"https://docs.khws.io/o/\"\nsitemap = false\nllms = false\n")
	if err != nil {
		t.Fatal(err)
	}
	f := cfg.Family
	if !f.IsRoot() || f.IsMember() {
		t.Errorf("a table without root is a root: %+v", f)
	}
	if f.Switcher == nil || !*f.Switcher {
		t.Errorf("switcher not read: %+v", f.Switcher)
	}
	if b := f.Bar; b == nil || b.Mark != "M" || b.Label != "L" || !b.Sites || len(b.Links) != 1 || b.Links[0].To != "https://khws.io/" {
		t.Errorf("bar not read: %+v", b)
	}
	if len(f.Sites) != 2 || f.Sites[0] != (config.FamilySite{Label: "Laco", URL: "https://docs.khws.io/laco/", Description: "D", Icon: "i-lucide-braces"}) {
		t.Errorf("sites not read: %+v", f.Sites)
	}
	if !f.Sites[0].PublishesSitemap() || f.Sites[1].PublishesSitemap() {
		t.Errorf("sitemap flags: %+v", f.Sites)
	}
	if !f.Sites[0].PublishesLLMs() || f.Sites[1].PublishesLLMs() {
		t.Errorf("llms flags: %+v", f.Sites)
	}
}

// A bar link may name a member's address when the bar does not list the
// members itself, and may point to any http or https address.
func TestFamilyBarLinksThatABrowserAccepts(t *testing.T) {
	_, err := load(t, "[site]\nurl = \"https://docs.khws.io\"\n"+
		"[family.bar]\nlinks = [{ label = \"Laco\", to = \"https://docs.khws.io/laco/\" }, { label = \"Code\", to = \"http://github.com/khwstolle\" }]\n"+
		"[[family.sites]]\nlabel = \"Laco\"\nurl = \"https://docs.khws.io/laco/\"\n")
	if err != nil {
		t.Fatal(err)
	}
}

func TestFamilyIsAbsentWithoutTheTable(t *testing.T) {
	cfg, err := load(t, "")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Family != nil || cfg.Family.IsRoot() || cfg.Family.IsMember() {
		t.Errorf("a site without [family] is neither root nor member: %+v", cfg.Family)
	}
}

func TestFamilyMember(t *testing.T) {
	cfg, err := load(t, "[site]\nurl = \"https://x.example/m/\"\n"+familyMember)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Family.IsMember() || cfg.Family.IsRoot() {
		t.Errorf("a table with root is a member: %+v", cfg.Family)
	}
}

func TestPublishesSitemap(t *testing.T) {
	yes, no := true, false
	for _, c := range []struct {
		name string
		set  *bool
		want bool
	}{{"unset", nil, true}, {"true", &yes, true}, {"false", &no, false}} {
		if got := (config.FamilySite{Sitemap: c.set}).PublishesSitemap(); got != c.want {
			t.Errorf("%s: PublishesSitemap = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestIsSet(t *testing.T) {
	cfg, err := load(t, "[site]\ndesign = \"x\"\n[legal.cookies]\npolicy = false\n")
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]bool{
		"site":                 true,
		"site.design":          true,
		"legal":                true,
		"legal.cookies":        true,
		"legal.cookies.policy": true,
		"site.favicon":         false,
		"legal.license":        false,
		"family":               false,
	} {
		if got := cfg.IsSet(key); got != want {
			t.Errorf("IsSet(%q) = %v, want %v", key, got, want)
		}
	}
}

// A key set to its default is still set, and a key of a dotted or inline
// table counts like one of a table with a header.
func TestIsSetSeesWhatTheFileWritesNotWhatItMeans(t *testing.T) {
	cfg, err := load(t, "legal = { cookies = { policy = false } }\n[site]\ntitle = \"Docs\"\n")
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.IsSet("site.title") || !cfg.IsSet("legal.cookies") || !cfg.IsSet("legal.cookies.policy") || cfg.IsSet("site.design") {
		t.Errorf("keys of the file not recorded")
	}
	if got := (&config.Config{}).IsSet("site.title"); got {
		t.Error("a configuration that was not loaded sets nothing")
	}
}

func TestNormalizeSiteURL(t *testing.T) {
	for in, want := range map[string]string{
		"https://a.io":                          "https://a.io/",
		"https://a.io/x":                        "https://a.io/x/",
		"https://a.io/x/?q#f":                   "https://a.io/x/",
		"https://docs.khws.io":                  "https://docs.khws.io/",
		"https://docs.khws.io/":                 "https://docs.khws.io/",
		"https://docs.khws.io/laco":             "https://docs.khws.io/laco/",
		"https://docs.khws.io/laco/?q=1#top":    "https://docs.khws.io/laco/",
		"HTTPS://Docs.KHWS.io/Laco":             "https://docs.khws.io/Laco/",
		"https://user:pw@docs.khws.io:8443/a/b": "https://docs.khws.io:8443/a/b/",
		"https://docs.khws.io:443/a":            "https://docs.khws.io/a/",
		"http://docs.khws.io:80/a":              "http://docs.khws.io/a/",
		"http://docs.khws.io:443/a":             "http://docs.khws.io:443/a/",
		"https://docs.khws.io:/a":               "https://docs.khws.io/a/",
		"https://[::1]:443/a":                   "https://[::1]/a/",
		"https://docs.khws.io/docs/../other/":   "https://docs.khws.io/other/",
		"https://docs.khws.io/a/./b/":           "https://docs.khws.io/a/b/",
		"https://docs.khws.io/../a":             "https://docs.khws.io/a/",
		"https://docs.khws.io/a/%2e%2e/b":       "https://docs.khws.io/b/",
		"https://docs.khws.io/a//b":             "https://docs.khws.io/a/b/",
		"https://docs.khws.io/a/..":             "https://docs.khws.io/",
		"https://docs.khws.io/a%20b":            "https://docs.khws.io/a%20b/",
		"/relative":                             "/relative",
	} {
		if got := config.NormalizeSiteURL(in); got != want {
			t.Errorf("NormalizeSiteURL(%q) = %q, want %q", in, got, want)
		}
	}
}
