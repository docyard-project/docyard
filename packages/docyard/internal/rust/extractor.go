package rust

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/docyard-project/docyard/packages/docyard/internal/proc"
	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

//go:embed extract-rust.sh
var extractScript []byte

// Options selects the crate to document and how.
type Options struct {
	// Name is the API name. It names the output; the package documented is the
	// one Crate's Cargo.toml declares.
	Name string
	// Crate is the directory holding the crate's Cargo.toml.
	Crate string
	// Features lists cargo features to enable; AllFeatures enables every one.
	// They are exclusive.
	Features    []string
	AllFeatures bool
	// Root is the project root; Source.File paths are made relative to it.
	// Empty leaves them relative to the directory the compiler ran in.
	Root string
	// CacheDir holds the cargo target directory that persists between runs, so
	// a rerun rebuilds only what changed. Empty uses a scratch directory under
	// TmpDir, and every run then builds from nothing.
	CacheDir string
	// TmpDir receives the script and its output.
	TmpDir string
}

// Extract runs the bundled extract-rust.sh against the crate and returns the
// docs file: items, crate version, and generator.
func Extract(opts Options) (*schema.File, error) {
	if len(opts.Features) > 0 && opts.AllFeatures {
		return nil, errors.New("rust extraction: features and all_features are exclusive")
	}
	// The extraction driver is a bash script, and Windows has no bash on PATH by
	// default. Without this the failure is an opaque exec error naming a binary
	// the user never asked for; say what is actually missing instead.
	if runtime.GOOS == "windows" {
		if _, err := exec.LookPath("bash"); err != nil {
			return nil, errors.New(
				"rust extraction needs bash, which was not found on PATH: " +
					"run docyard from Git Bash, MSYS2, or WSL, or extract Rust APIs on Linux/macOS")
		}
	}

	scriptPath := filepath.Join(opts.TmpDir, "extract-rust.sh")
	if err := os.WriteFile(scriptPath, extractScript, 0o755); err != nil {
		return nil, fmt.Errorf("write script: %w", err)
	}

	pkg, err := ReadManifest(opts.Crate, opts.Name)
	if err != nil {
		return nil, err
	}
	targetDir := filepath.Join(opts.TmpDir, "target")
	if opts.CacheDir != "" {
		targetDir = TargetDir(opts.CacheDir, opts.Crate, opts.Name)
	}

	outPath := filepath.Join(opts.TmpDir, "rust.json")
	args := []string{scriptPath,
		"--crate-dir", opts.Crate,
		"--package", pkg.Package,
		"--lib-name", pkg.Lib,
		"--target-dir", targetDir,
		"--out", outPath,
	}
	switch {
	case opts.AllFeatures:
		args = append(args, "--all-features")
	case len(opts.Features) > 0:
		args = append(args, "--features", strings.Join(opts.Features, ","))
	}
	cmd := proc.Command("bash", args...)
	var tail tailBuffer
	cmd.Stderr = io.MultiWriter(os.Stderr, &tail)
	if err := cmd.Run("rust extractor"); err != nil {
		// The script and cargo explain themselves on standard error; keep the
		// end of it with the error so a caller that reports only the error
		// still says why.
		if msg := tail.String(); msg != "" {
			return nil, fmt.Errorf("%w\n%s", err, msg)
		}
		return nil, err
	}

	b, err := os.ReadFile(outPath)
	if err != nil {
		return nil, fmt.Errorf("read output: %w", err)
	}
	doc, err := ParseRustdoc(b)
	if err != nil {
		return nil, err
	}

	base := sourceBase(opts.Crate, doc)
	res, err := Normalize(doc, NormalizeOptions{
		ReadSource: func(file string) ([]byte, bool) {
			if filepath.IsAbs(file) {
				return nil, false
			}
			data, err := os.ReadFile(filepath.Join(base, filepath.FromSlash(file)))
			return data, err == nil
		},
		ProjectPath: func(file string) string { return schema.ProjectPath(opts.Root, base, file) },
	})
	if err != nil {
		return nil, err
	}

	f := schema.NewFile(schema.LangRust, opts.Name)
	f.Generator.Tool = "rustdoc-json"
	f.Generator.ToolVersion = fmt.Sprint(doc.FormatVersion)
	f.Version = doc.CrateVersion
	f.Root = res.Root
	f.Items = res.Items
	f.Diagnostics = res.Diagnostics
	return &f, nil
}

// sourceBase returns the directory span file names are relative to. cargo runs
// the compiler in the workspace root, which is the crate directory or one of
// its parents.
func sourceBase(crate string, doc *RustdocFile) string {
	root := doc.item(doc.Root)
	if root == nil || root.Span == nil || filepath.IsAbs(root.Span.Filename) {
		return crate
	}
	for dir := crate; ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(root.Span.Filename))); err == nil {
			return dir
		}
		if filepath.Dir(dir) == dir {
			return crate
		}
	}
}

var unsafeName = regexp.MustCompile(`[^A-Za-z0-9_.-]+`)

// TargetDir returns the persistent cargo target directory for a crate below a
// cache directory. The directory name combines the package name with a hash of
// the crate path, so two crates with one name do not share a build.
func TargetDir(cacheDir, crate, name string) string {
	abs, err := filepath.Abs(crate)
	if err != nil {
		abs = crate
	}
	sum := sha256.Sum256([]byte(abs))
	return filepath.Join(cacheDir, "rust", unsafeName.ReplaceAllString(name, "_")+"-"+hex.EncodeToString(sum[:4]), "target")
}

// Manifest names what a crate's Cargo.toml declares.
type Manifest struct {
	// Package is the cargo package to document.
	Package string
	// Lib is the name of the library target, which names the rustdoc JSON file.
	Lib string
}

// ReadManifest reads the package and library names of the crate in dir. The
// library name is the [lib] name, or the package name with dashes turned into
// underscores. A directory whose manifest only declares a workspace has no
// package of its own; member names the member to document there.
func ReadManifest(dir, member string) (Manifest, error) {
	data, err := os.ReadFile(filepath.Join(dir, "Cargo.toml"))
	if err != nil {
		return Manifest{}, fmt.Errorf("rust crate %s: %w", dir, err)
	}
	var doc struct {
		Package struct {
			Name string `toml:"name"`
		} `toml:"package"`
		Lib struct {
			Name string `toml:"name"`
		} `toml:"lib"`
		Workspace *struct{} `toml:"workspace"`
	}
	if err := toml.Unmarshal(data, &doc); err != nil {
		return Manifest{}, fmt.Errorf("rust crate %s: Cargo.toml: %w", dir, err)
	}
	m := Manifest{Package: doc.Package.Name, Lib: doc.Lib.Name}
	if m.Package == "" {
		if doc.Workspace == nil {
			return Manifest{}, fmt.Errorf("rust crate %s: Cargo.toml declares no [package]; point crate at the directory of the crate to document", dir)
		}
		m.Package = member
	}
	if m.Lib == "" {
		m.Lib = strings.ReplaceAll(m.Package, "-", "_")
	}
	return m, nil
}

// tailBuffer keeps the end of what is written to it.
type tailBuffer struct{ buf bytes.Buffer }

const tailLimit = 4096

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.buf.Write(p)
	if over := t.buf.Len() - tailLimit; over > 0 {
		t.buf.Next(over)
	}
	return len(p), nil
}

func (t *tailBuffer) String() string { return strings.TrimSpace(t.buf.String()) }
