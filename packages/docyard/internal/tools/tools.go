// Package tools names the programs docyard runs and where each one is. A
// program is looked up on PATH by its name unless its location was given for
// this run, by a flag (--python) or an environment variable (DOCYARD_PYTHON).
// The location belongs to the machine, not to the project, so docyard.toml
// has no setting for it.
package tools

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Names are the programs whose location can be given, in the order the
// command line lists their flags.
var Names = []string{"python", "node", "bun", "npm", "cargo", "git", "uv"}

// What each program is for, shown in the help text of its flag.
var purpose = map[string]string{
	"python": "the Python that extracts Python APIs and can import griffe",
	"node":   "the Node that builds and serves the site",
	"bun":    "the Bun that installs the site's dependencies",
	"npm":    "the npm that installs the site's dependencies when there is no Bun",
	"cargo":  "the cargo that extracts Rust APIs",
	"git":    "the git that fetches git sources, reads past versions, and publishes",
	"uv":     "the uv that builds packages for the Python index",
}

var given = map[string]string{}

// EnvName is the environment variable that gives a program's location.
func EnvName(name string) string { return "DOCYARD_" + strings.ToUpper(name) }

// Help is the description of a program's flag.
func Help(name string) string {
	return fmt.Sprintf("Path to %s (default: found on PATH; or $%s)", purpose[name], EnvName(name))
}

// Use makes the file at path the program of that name for the rest of the
// run. Its directory goes first on PATH as well, so a script that starts the
// program by its name (the site's own build tools start node that way) gets
// the same one.
func Use(name, path string) error {
	if _, ok := purpose[name]; !ok {
		return fmt.Errorf("%s is not a program whose location can be given", name)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if info, err := os.Stat(abs); err != nil || info.IsDir() {
		return fmt.Errorf("--%s (or $%s): %q is not a program", name, EnvName(name), path)
	}
	given[name] = abs
	dir := filepath.Dir(abs)
	return os.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// Reset forgets every given location. It does not restore PATH.
func Reset() { given = map[string]string{} }

// Path is what to run for a program: its given location, or its name.
func Path(name string) string {
	if path, ok := given[name]; ok {
		return path
	}
	return name
}

// Look finds a program: its given location, or the one on PATH.
func Look(name string) (string, error) {
	if path, ok := given[name]; ok {
		return path, nil
	}
	return exec.LookPath(name)
}

// Python is the interpreter to run: the given one, or python3, or python
// where there is no python3.
func Python() string {
	if path, ok := given["python"]; ok {
		return path
	}
	if _, err := exec.LookPath("python3"); err != nil {
		return "python"
	}
	return "python3"
}
