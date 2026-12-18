package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// taggedRepository makes a git repository holding a docyard.toml and the
// docs/index.md of one commit, tagged tag.
func taggedRepository(t *testing.T, tag string) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not in PATH")
	}
	dir := t.TempDir()
	put(t, dir, "docyard.toml", "[versions]\n")
	put(t, dir, "docs/index.md", "# "+tag+"\n")
	for _, args := range [][]string{
		{"init", "-q"},
		{"add", "."},
		{"-c", "user.name=test", "-c", "user.email=test@example.org", "commit", "-q", "-m", "release"},
		{"tag", tag},
	} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}
	return dir
}

func listedTags(t *testing.T, out string) []string {
	t.Helper()
	var slots []struct{ Tag string }
	if err := json.Unmarshal([]byte(out), &slots); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	var tags []string
	for _, s := range slots {
		tags = append(tags, s.Tag)
	}
	return tags
}

func TestVersionsListsTheTagsOfTheProjectGivenByRoot(t *testing.T) {
	project := taggedRepository(t, "v0.1.0")
	elsewhere := taggedRepository(t, "v1.0.0")
	chdir(t, elsewhere)

	code, out, errOut := docyard(t, "versions", "--root", project)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if tags := listedTags(t, out); len(tags) != 1 || tags[0] != "v0.1.0" {
		t.Errorf("listed %v, want the project's v0.1.0 and not the working directory's v1.0.0", tags)
	}
}

func TestVersionsListsTheTagsOfTheProjectGivenByTheEnvironment(t *testing.T) {
	project := taggedRepository(t, "v0.1.0")
	chdir(t, taggedRepository(t, "v1.0.0"))
	t.Setenv("DOCYARD_ROOT", project)

	code, out, errOut := docyard(t, "versions")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if tags := listedTags(t, out); len(tags) != 1 || tags[0] != "v0.1.0" {
		t.Errorf("listed %v, want v0.1.0", tags)
	}
}

func TestVersionsListsTheTagsOfTheConfigurationFilesDirectory(t *testing.T) {
	project := taggedRepository(t, "v0.1.0")
	chdir(t, taggedRepository(t, "v1.0.0"))

	code, out, errOut := docyard(t, "versions", "--config", filepath.Join(project, "docyard.toml"))
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if tags := listedTags(t, out); len(tags) != 1 || tags[0] != "v0.1.0" {
		t.Errorf("listed %v, want v0.1.0", tags)
	}
}

func TestVersionsExtractArchivesFromTheProjectGivenByRoot(t *testing.T) {
	project := taggedRepository(t, "v0.1.0")
	chdir(t, taggedRepository(t, "v1.0.0"))
	out := filepath.Join(t.TempDir(), "versions")

	code, _, errOut := docyard(t, "versions", "--root", project, "--extract", "--out", out)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	index, err := os.ReadFile(filepath.Join(out, "v0.1", "index.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(index) != "# v0.1.0\n" {
		t.Errorf("extracted %q, want the project's page", index)
	}
}
