package build

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/versions"
)

func TestPastSiteVersionsCarryTheirAPIs(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not in PATH")
	}
	repo := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	put := func(name, body string) {
		t.Helper()
		path := filepath.Join(repo, "docs", name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q", "-b", "main")
	put("pets.yaml", strings.Replace(extractSpec, "/pets:", "/old:", 1))
	git("add", "-A")
	git("commit", "-qm", "v1")
	git("tag", "v1.0.0")
	put("pets.yaml", extractSpec)
	put("toys.yaml", strings.Replace(extractSpec, "Pets", "Toys", 1))
	git("add", "-A")
	git("commit", "-qm", "now")

	// The project is a subdirectory of the repository, as docs often are.
	p := &config.Project{Root: filepath.Join(repo, "docs"), Config: &config.Config{APIs: []config.API{
		{Language: "openapi", Name: "pets", Src: "pets.yaml", SourceURL: "https://h/{rev}/{path}"},
		{Language: "openapi", Name: "toys", Src: "toys.yaml"},
	}}}
	dest := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dest, "@v0.9"), 0o755); err != nil {
		t.Fatal(err)
	}
	var log bytes.Buffer
	err := siteVersionAPIs(p, Options{NoCache: true, Stderr: &log}, []versions.Slot{{Slug: "v1.0", Tag: "v1.0.0"}}, dest, nil)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dest, "@v1.0", "pets.docs.json"))
	if err != nil {
		t.Fatalf("pets at v1.0: %v\n%s", err, log.String())
	}
	if !strings.Contains(string(data), "/old") {
		t.Error("pets at v1.0 was not read from the tag")
	}
	tagCommit, err := exec.Command("git", "-C", repo, "rev-parse", "v1.0.0^{commit}").Output()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"rev": "`+strings.TrimSpace(string(tagCommit))+`"`) {
		t.Error("source links of v1.0 must use the tag's commit")
	}
	if _, err := os.Stat(filepath.Join(dest, "@v1.0", "toys.docs.json")); err == nil {
		t.Error("toys did not exist at v1.0 and must be left out")
	}
	if !strings.Contains(log.String(), "toys is left out") {
		t.Errorf("no warning about toys:\n%s", log.String())
	}
	if _, err := os.Stat(filepath.Join(dest, "@v0.9")); err == nil {
		t.Error("a version that is no longer built must be removed")
	}
}
