package run

import (
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

func versionOf(t *testing.T, api config.API, root string, files map[string]string) *schema.File {
	t.Helper()
	for name, body := range files {
		write(t, root, name, body)
	}
	f := schema.NewFile(api.Language, api.EffectiveName())
	fillVersion(&f, api, root)
	return &f
}

func TestFillVersionReadsTheManifestWhenTheExtractorFoundNone(t *testing.T) {
	cases := []struct {
		name  string
		api   config.API
		files map[string]string
		want  string
		from  string
	}{
		{
			"python pyproject above the package",
			config.API{Language: "python", Src: "src/lib"},
			map[string]string{"src/lib/__init__.py": "", "pyproject.toml": "[project]\nname='lib'\nversion='0.2.0'\n"},
			"0.2.0", "pyproject.toml",
		},
		{
			"python poetry",
			config.API{Language: "python", Src: "lib"},
			map[string]string{"pyproject.toml": "[tool.poetry]\nname='lib'\nversion='3.1.0'\n"},
			"3.1.0", "pyproject.toml",
		},
		{
			"typescript package.json beside the entry",
			config.API{Language: "typescript", Src: "ui/index.ts"},
			map[string]string{"ui/index.ts": "", "ui/package.json": `{"name":"ui","version":"1.4.2"}`},
			"1.4.2", "ui/package.json",
		},
		{
			"rust crate manifest",
			config.API{Language: "rust", Src: "core"},
			map[string]string{"core/Cargo.toml": "[package]\nname='core'\nversion='0.9.1'\n"},
			"0.9.1", "core/Cargo.toml",
		},
		{
			"rust workspace version",
			config.API{Language: "rust", Src: "crates/core"},
			map[string]string{
				"crates/core/Cargo.toml": "[package]\nname='core'\nversion.workspace = true\n",
				"Cargo.toml":             "[workspace]\nmembers=['crates/core']\n[workspace.package]\nversion='2.0.0'\n",
			},
			"2.0.0", "Cargo.toml",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := versionOf(t, tc.api, t.TempDir(), tc.files)
			if f.Version != tc.want {
				t.Fatalf("version: got %q, want %q", f.Version, tc.want)
			}
			if len(f.Diagnostics) != 1 || f.Diagnostics[0].Level != schema.LevelInfo ||
				f.Diagnostics[0].File != tc.from || !strings.Contains(f.Diagnostics[0].Message, "read from "+tc.from) {
				t.Errorf("diagnostics: got %+v, want one info naming %s", f.Diagnostics, tc.from)
			}
		})
	}
}

func TestFillVersionLeavesAnExtractorVersionAlone(t *testing.T) {
	root := t.TempDir()
	write(t, root, "pyproject.toml", "[project]\nversion='9'\n")
	f := schema.NewFile("python", "lib")
	f.Version = "0.2.0"
	fillVersion(&f, config.API{Language: "python", Src: "lib"}, root)
	if f.Version != "0.2.0" || len(f.Diagnostics) != 0 {
		t.Errorf("got version %q and %+v", f.Version, f.Diagnostics)
	}
}

func TestFillVersionReportsWhereItLookedWhenThereIsNone(t *testing.T) {
	root := t.TempDir()
	f := versionOf(t, config.API{Language: "python", Src: "lib"}, root,
		map[string]string{"pyproject.toml": "[project]\nname='lib'\ndynamic=['version']\n"})
	if f.Version != "" {
		t.Fatalf("version: got %q", f.Version)
	}
	if len(f.Diagnostics) != 1 || !strings.Contains(f.Diagnostics[0].Message, "pyproject.toml declares none") {
		t.Errorf("diagnostics: %+v", f.Diagnostics)
	}

	empty := versionOf(t, config.API{Language: "typescript", Src: "x.ts"}, t.TempDir(), nil)
	if len(empty.Diagnostics) != 1 || !strings.Contains(empty.Diagnostics[0].Message, "there is no package.json") {
		t.Errorf("diagnostics: %+v", empty.Diagnostics)
	}
}
