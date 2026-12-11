package tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fake(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestAProgramWithoutAPathIsLookedUpByName(t *testing.T) {
	t.Cleanup(Reset)
	if got := Path("node"); got != "node" {
		t.Errorf("Path(node) = %q", got)
	}
}

func TestUseMakesTheGivenFileTheProgram(t *testing.T) {
	t.Cleanup(Reset)
	t.Setenv("PATH", "/usr/bin")
	node := fake(t, "node24")
	if err := Use("node", node); err != nil {
		t.Fatal(err)
	}
	if got := Path("node"); got != node {
		t.Errorf("Path(node) = %q, want %q", got, node)
	}
	if got, err := Look("node"); err != nil || got != node {
		t.Errorf("Look(node) = %q, %v", got, err)
	}
	// Scripts that start the program by name find its directory first.
	if first := strings.Split(os.Getenv("PATH"), string(os.PathListSeparator))[0]; first != filepath.Dir(node) {
		t.Errorf("PATH starts with %q, want %q", first, filepath.Dir(node))
	}
}

func TestUseRefusesAMissingFileAndAnUnknownProgram(t *testing.T) {
	t.Cleanup(Reset)
	if err := Use("node", filepath.Join(t.TempDir(), "absent")); err == nil || !strings.Contains(err.Error(), "--node") {
		t.Errorf("missing file: %v", err)
	}
	if err := Use("perl", fake(t, "perl")); err == nil {
		t.Error("an unknown program was accepted")
	}
}

func TestPythonPrefersTheGivenInterpreter(t *testing.T) {
	t.Cleanup(Reset)
	python := fake(t, "python3.13")
	if err := Use("python", python); err != nil {
		t.Fatal(err)
	}
	if got := Python(); got != python {
		t.Errorf("Python() = %q", got)
	}
}

func TestEnvNameIsTheUpperCaseProgram(t *testing.T) {
	if got := EnvName("python"); got != "DOCYARD_PYTHON" {
		t.Errorf("EnvName = %q", got)
	}
}
