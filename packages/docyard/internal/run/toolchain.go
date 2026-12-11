package run

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/tools"
)

// probeTimeout bounds one version query; a tool that does not answer is
// recorded as unavailable, which differs from any version it reports.
const probeTimeout = 20 * time.Second

// toolchainVersions reports the versions of the programs the language's
// extractor runs, as "name: version" lines in a fixed order. dir is where the
// extractor runs them (rustup resolves its toolchain per directory). A program
// that is missing or does not answer is reported as such: the line then
// differs from the one a working installation gives, so installing it
// invalidates the cache.
func toolchainVersions(language, dir, root string) ([]string, error) {
	var out []string
	add := func(name, version string) {
		out = append(out, name+": "+version)
	}
	switch language {
	case config.LangPython:
		python := tools.Python()
		add("python", probe(dir, python, "-c", "import sys; print(sys.version)"))
		add("griffe", probe(dir, python, "-c", "import importlib.metadata as m; print(m.version('griffe'))"))
	case config.LangTypeScript:
		add("node", probe(dir, tools.Path("node"), "--version"))
		add("tsc", probe(dir, "tsc", "--version"))
		// The compiler package the extractor loads is the first it finds in
		// the project, the working directory, or NODE_PATH.
		cwd, _ := os.Getwd()
		var homes []string
		homes = append(homes, ancestors(dir, root)...)
		homes = append(homes, cwd)
		for _, p := range filepath.SplitList(os.Getenv("NODE_PATH")) {
			homes = append(homes, filepath.Dir(p))
		}
		for _, home := range homes {
			add("typescript@"+home, packageVersion(filepath.Join(home, "node_modules", "typescript", "package.json")))
		}
	case config.LangRust:
		add("rustc", probe(dir, "rustc", "--version", "--verbose"))
		add("cargo", probe(dir, tools.Path("cargo"), "--version"))
	case config.LangOpenAPI:
		// Read by this program itself; the executable hash covers it.
	default:
		return nil, fmt.Errorf("unsupported language: %s", language)
	}
	return out, nil
}

var (
	probeMu    sync.Mutex
	probeCache = map[string]string{}
)

// probe runs a program and returns its trimmed output, or a description of
// why there is none. Answers are remembered for the life of the process.
func probe(dir, program string, args ...string) string {
	key := dir + "\x00" + program + "\x00" + strings.Join(args, "\x00")
	probeMu.Lock()
	defer probeMu.Unlock()
	if v, ok := probeCache[key]; ok {
		return v
	}
	v := runProbe(dir, program, args...)
	probeCache[key] = v
	return v
}

func runProbe(dir, program string, args ...string) string {
	path, err := exec.LookPath(program)
	if err != nil {
		return "not found"
	}
	ctx, cancel := context.WithTimeout(context.Background(), probeTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	if info, err := os.Stat(dir); err == nil && info.IsDir() {
		cmd.Dir = dir
	}
	out, err := cmd.Output()
	if err != nil {
		return "failed: " + err.Error()
	}
	return path + " " + strings.TrimSpace(string(out))
}

// packageVersion reads the version of a package.json, or says it is absent.
func packageVersion(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return "absent"
	}
	if v := readPackageJSON(data); v != "" {
		return v
	}
	return "unversioned"
}
