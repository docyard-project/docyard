package site

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A static host and Nitro's server serve a file whose name holds a "%" at
// different addresses, so the build rejects it before it writes anything.
func TestMaterializeRejectsAPercentInAnAssetName(t *testing.T) {
	p := project(t, `[site]
title = "Pets"
assets = "assets"
`,
		"docs/index.md", "# Hi",
		"assets/api/pets/default/total%24.md", "Project file\n",
		"assets/100%.txt", "A bare percent sign\n",
		"assets/50%off/a.txt", "In a folder\n",
		"assets/plain/a b&c.md", "No percent sign\n",
	)
	_, err := Materialize(p, "")
	if err == nil {
		t.Fatal("Materialize accepted asset names with a percent sign")
	}
	msg := err.Error()
	for _, want := range []string{
		`site.assets: the file assets/api/pets/default/total%24.md has "%" in its name, which addresses read as the start of a percent escape; rename it without "%"`,
		// A "%" without two hex digits after it is no escape; the message
		// fits it as well.
		`site.assets: the file assets/100%.txt has "%" in its name, which addresses read as the start of a percent escape; rename it without "%"`,
		`site.assets: the folder assets/50%off has "%" in its name`,
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("error lacks %q:\n%s", want, msg)
		}
	}
	for _, unwanted := range []string{"50%off/a.txt", "a b&c.md"} {
		if strings.Contains(msg, unwanted) {
			t.Errorf("error names %s:\n%s", unwanted, msg)
		}
	}
	if exists(filepath.Join(p.Root, ".docyard", "site")) {
		t.Error("the workspace was written before the check")
	}
}

func TestMaterializeAcceptsAssetNamesWithoutAPercentSign(t *testing.T) {
	p := project(t, `[site]
title = "Pets"
assets = "assets"
`,
		"docs/index.md", "# Hi",
		"assets/api/pets/default/find pets<all>.md", "Project file\n",
		"assets/a&b.md", "Project file\n",
	)
	ws, err := Materialize(p, "")
	if err != nil {
		t.Fatal(err)
	}
	if !exists(filepath.Join(ws, "public", "api", "pets", "default", "find pets<all>.md")) {
		t.Error("the asset was not copied")
	}
}

func TestCheckNamesReportsNamesWhenTheWalkFails(t *testing.T) {
	dir := t.TempDir()
	// The walk visits names in order: the rejected file, then the loop.
	if err := os.WriteFile(filepath.Join(dir, "a%.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(dir, filepath.Join(dir, "z-self")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	err := CheckNames("site.assets", dir, "assets")
	if err == nil {
		t.Fatal("CheckNames reported nothing")
	}
	for _, want := range []string{`the file assets/a%.txt has "%"`, "link loop"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error lacks %q: %v", want, err)
		}
	}
}
