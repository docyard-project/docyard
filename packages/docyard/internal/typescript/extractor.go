// Package typescript extracts a TypeScript library's public API by running the
// bundled extract-typescript.mjs (TypeScript compiler API) with Node, and turns
// its output into a schema version 2 docs file.
package typescript

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/proc"
	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
	"github.com/docyard-project/docyard/packages/docyard/internal/tools"
)

//go:embed extract-typescript.mjs
var extractScript []byte

// exitNoCompiler is the script's exit code for a missing TypeScript compiler.
const exitNoCompiler = 3

// ErrNoCompiler is returned (wrapped) when Node cannot find a TypeScript 5
// compiler to run the extraction with.
var ErrNoCompiler = errors.New("typescript extractor: no usable TypeScript compiler")

// Options selects what to document and how.
type Options struct {
	// Name is the API name; it names the root item of the tree.
	Name string
	// Src is the entry .ts or .d.ts file, or a directory containing index.ts,
	// index.d.ts, or src/index.ts.
	Src string
	// Entry is the entry file relative to Src when Src is a directory; empty
	// means the default entry.
	Entry string
	// Tsconfig is the tsconfig.json to compile with; empty means the closest
	// one above the entry, and none at all means compiler defaults.
	Tsconfig string
	// Root is the project root: Source.File paths in the result are relative
	// to it. Empty means the directory of the closest package.json above the
	// entry (the entry's own directory when there is none).
	Root string
	// TmpDir receives the script and its output.
	TmpDir string
}

// Extract runs the bundled extract-typescript.mjs against the entry and
// returns the docs file for the library.
func Extract(opts Options) (*schema.File, error) {
	payload, err := run(opts)
	if err != nil {
		return nil, err
	}
	return convert(opts, payload)
}

func run(opts Options) (*payload, error) {
	src := opts.Src
	if opts.Entry != "" {
		src = filepath.Join(src, opts.Entry)
	}
	scriptPath := filepath.Join(opts.TmpDir, "extract-typescript.mjs")
	if err := os.WriteFile(scriptPath, extractScript, 0o755); err != nil {
		return nil, fmt.Errorf("write script: %w", err)
	}

	outPath := filepath.Join(opts.TmpDir, "typescript.json")
	args := []string{scriptPath, "--name", opts.Name, "--src", src, "--out", outPath}
	if opts.Tsconfig != "" {
		args = append(args, "--tsconfig", opts.Tsconfig)
	}
	cmd := proc.Command(tools.Path("node"), args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run("typescript extractor"); err != nil {
		return nil, failure(err, stderr.String())
	}

	b, err := os.ReadFile(outPath)
	if err != nil {
		return nil, fmt.Errorf("read output: %w", err)
	}
	var p payload
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return nil, fmt.Errorf("parse output: %w", err)
	}
	return &p, nil
}

// failure turns a failed script run into an error that says what to do: the
// script's own message, and for a missing compiler the sentinel callers test.
func failure(err error, stderr string) error {
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == exitNoCompiler {
		return fmt.Errorf("%w: %s", ErrNoCompiler, scriptMessage(stderr))
	}
	return WithDetail(err, stderr)
}

// scriptMessage drops the script's "extract-typescript: " prefix.
func scriptMessage(stderr string) string {
	return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(stderr), "extract-typescript:"))
}

// WithDetail appends the script's stderr to err, when there is any. A failure
// with empty stderr (the extractor dying before it can report anything) would
// otherwise produce an error ending in a dangling ": ".
func WithDetail(err error, stderr string) error {
	detail := scriptMessage(stderr)
	if detail == "" {
		return err
	}
	return fmt.Errorf("%w: %s", err, detail)
}
