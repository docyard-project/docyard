package source

import (
	"strings"
	"testing"
)

func TestParseReadsEveryForm(t *testing.T) {
	cases := []struct {
		in   string
		want Spec
	}{
		{"src/mylib", Spec{Kind: KindPath, Path: "src/mylib"}},
		{"./npm:x", Spec{Kind: KindPath, Path: "./npm:x"}},
		{`C:\proj\lib`, Spec{Kind: KindPath, Path: `C:\proj\lib`}},
		{"/abs/lib", Spec{Kind: KindPath, Path: "/abs/lib"}},
		{"pypi:torchmatch", Spec{Kind: KindPyPI, Name: "torchmatch"}},
		{"pypi:torchmatch@1.4.2", Spec{Kind: KindPyPI, Name: "torchmatch", Version: "1.4.2"}},
		{"pypi:my.pkg-name@1.0#src/my_pkg", Spec{Kind: KindPyPI, Name: "my.pkg-name", Version: "1.0", Sub: "src/my_pkg"}},
		{"npm:widgets", Spec{Kind: KindNPM, Name: "widgets"}},
		{"npm:@acme/widgets", Spec{Kind: KindNPM, Name: "@acme/widgets"}},
		{"npm:@acme/widgets@2.1.0", Spec{Kind: KindNPM, Name: "@acme/widgets", Version: "2.1.0"}},
		{"crates:serde@1.0.200", Spec{Kind: KindCrates, Name: "serde", Version: "1.0.200"}},
		{"git+https://github.com/org/repo", Spec{Kind: KindGit, URL: "https://github.com/org/repo"}},
		{"git+https://github.com/org/repo@v2.0.0#crates/core", Spec{Kind: KindGit, URL: "https://github.com/org/repo", Version: "v2.0.0", Sub: "crates/core"}},
		{"git+https://github.com/org/repo@release/2.x", Spec{Kind: KindGit, URL: "https://github.com/org/repo", Version: "release/2.x"}},
		{"git+ssh://git@github.com/org/repo.git@main", Spec{Kind: KindGit, URL: "ssh://git@github.com/org/repo.git", Version: "main"}},
		{"git+ssh://git@github.com/org/repo.git", Spec{Kind: KindGit, URL: "ssh://git@github.com/org/repo.git"}},
		{"git+file:///srv/repo@abc123", Spec{Kind: KindGit, URL: "file:///srv/repo", Version: "abc123"}},
		{"https://example.com/api/openapi.yaml", Spec{Kind: KindHTTPS, URL: "https://example.com/api/openapi.yaml"}},
	}
	for _, c := range cases {
		got, err := Parse(c.in)
		if err != nil {
			t.Errorf("Parse(%q): %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("Parse(%q) = %+v, want %+v", c.in, got, c.want)
		}
		if got.String() != c.in {
			t.Errorf("Parse(%q).String() = %q", c.in, got.String())
		}
	}
}

func TestParseRejectsMalformedSources(t *testing.T) {
	cases := map[string]string{
		"":                               "empty",
		"pypi:":                          "package name",
		"pypi:torch match":               "package name",
		"pypi:x@":                        "version",
		"npm:@acme":                      "package name",
		"npm:Widgets":                    "package name",
		"crates:a/b":                     "package name",
		"pypi:x#":                        "path inside",
		"pypi:x#../up":                   "path inside",
		"pypi:x#/abs":                    "path inside",
		"git+https://":                   "repository",
		"git+ftp://host/repo":            "git+https",
		"http://example.com/openapi.yml": "https",
		"https://example.com/a.yml#frag": "fragment",
		"git+https://host/repo@":         "revision",
	}
	for in, want := range cases {
		_, err := Parse(in)
		if err == nil {
			t.Errorf("Parse(%q) succeeded, want an error about %s", in, want)
			continue
		}
		if !strings.Contains(err.Error(), want) {
			t.Errorf("Parse(%q) = %v, want it to mention %q", in, err, want)
		}
	}
}

func TestRemote(t *testing.T) {
	for in, want := range map[string]bool{"lib": false, "pypi:x": true, "https://h/a.yaml": true} {
		s, err := Parse(in)
		if err != nil {
			t.Fatal(err)
		}
		if s.Remote() != want {
			t.Errorf("Parse(%q).Remote() = %v", in, s.Remote())
		}
	}
}
