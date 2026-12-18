package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// taggedRepository makes a git repository holding a docyard.toml with
// [versions], tagged tag.
func taggedRepository(t *testing.T, tag string) string {
	t.Helper()
	return repositoryWith(t, tag, map[string]string{"docyard.toml": "[versions]\n"})
}

// repositoryWith makes a git repository of one commit holding extra, and the
// docs/index.md of the tag, tagged tag.
func repositoryWith(t *testing.T, tag string, extra map[string]string) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not in PATH")
	}
	dir := t.TempDir()
	for name, body := range extra {
		put(t, dir, name, body)
	}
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

func TestVersionsListsTheTagsOfARelativeRoot(t *testing.T) {
	parent := t.TempDir()
	project := taggedRepository(t, "v0.1.0")
	if err := os.Rename(project, filepath.Join(parent, "project")); err != nil {
		t.Fatal(err)
	}
	chdir(t, parent)

	code, out, errOut := docyard(t, "versions", "--root", "project")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if tags := listedTags(t, out); len(tags) != 1 || tags[0] != "v0.1.0" {
		t.Errorf("listed %v, want v0.1.0", tags)
	}
}

func TestVersionsNeedsNoConfigurationFile(t *testing.T) {
	chdir(t, repositoryWith(t, "v0.2.0", nil))

	code, out, errOut := docyard(t, "versions")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if tags := listedTags(t, out); len(tags) != 1 || tags[0] != "v0.2.0" {
		t.Errorf("listed %v, want v0.2.0", tags)
	}
}

func TestVersionsReportsConflictingConfigurationFiles(t *testing.T) {
	repo := repositoryWith(t, "v0.3.0", map[string]string{"docyard.toml": "", ".docyard.toml": ""})
	chdir(t, repo)

	code, out, errOut := docyard(t, "versions")
	if code == 0 {
		t.Fatalf("exit 0 with both configuration files, listed:\n%s", out)
	}
	if !strings.Contains(errOut, "both") {
		t.Errorf("the error does not name the conflict:\n%s", errOut)
	}
}

// A relative --out is in the project, as the --out of docyard extract is.
func TestVersionsExtractsToARelativeOutInTheProject(t *testing.T) {
	project := taggedRepository(t, "v0.1.0")
	elsewhere := t.TempDir()
	chdir(t, elsewhere)

	code, _, errOut := docyard(t, "versions", "--root", project, "--extract", "--out", "versions")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if _, err := os.Stat(filepath.Join(project, "versions", "v0.1", "index.md")); err != nil {
		t.Errorf("not extracted into the project: %v", err)
	}
	if _, err := os.Stat(filepath.Join(elsewhere, "versions")); err == nil {
		t.Error("extracted into the working directory")
	}
}
