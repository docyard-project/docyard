package run

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/lock"
	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

// Options tune how a set of APIs is extracted.
type Options struct {
	// Strict makes an API fail when its file carries a warning. An error
	// diagnostic, which means part of the API is missing, fails it always.
	Strict bool
	// CacheDir is the cache directory (see CacheDir): each API's cached result
	// and the build products of extractors that keep them. Empty extracts
	// every API from nothing, without consulting or writing a cache.
	CacheDir string
	// Log receives one line per API as it starts and finishes. Nil is silent.
	Log io.Writer
	// CacheScope keeps the cached results of this run apart from the
	// project's own, so extracting a past site version neither reads nor
	// prunes them. Empty is the project's own scope.
	CacheScope string
	// SourceDir keeps fetched sources; empty uses DefaultSourceDir.
	SourceDir string
	// Rev is the revision {rev} stands for in the source links of an
	// unversioned API whose src is a local path, when root is not a git
	// checkout (a past site version's tree). Empty reads the git revision of
	// root.
	Rev string
	// Top is the top of the copied tree root lies in (a past site version's
	// tree in the source cache): a TypeScript API without a tsconfig looks for
	// one only up to it. Empty searches above root as usual.
	Top string
	// Pins holds the docyard.lock entries of remote APIs by PinKey, as
	// CurrentPins keeps them. An API with an entry is extracted at the commits
	// and registry releases it records, without listing versions or resolving
	// tags; one without is resolved from its source. Nil resolves every source.
	Pins map[string]lock.Entry
}

// Result is the outcome of extracting one API.
type Result struct {
	// Name is the API's name, also when extraction failed.
	Name     string
	Language string
	// File is the extracted file, nil when extraction itself failed. An API
	// that failed on its diagnostics keeps its file, so the partial result and
	// the diagnostics that explain it are written.
	File *schema.File
	// Cached is true when File came from the cache instead of an extractor.
	Cached bool
	// Err is why the API failed, naming the API; nil when it did not.
	Err error
	// Version is the version this result is of; "" for an unversioned API.
	Version string
}

// label names the result in messages: the API, and its version if any.
func (r Result) label() string {
	if r.Version == "" {
		return r.Name
	}
	return r.Name + " " + r.Version
}

// Failed reports whether the API did not produce a usable file.
func (r Result) Failed() bool { return r.Err != nil }

// Count returns how many diagnostics of level the result's file carries.
func (r Result) Count(level string) int {
	n := 0
	if r.File != nil {
		for _, d := range r.File.Diagnostics {
			if d.Level == level {
				n++
			}
		}
	}
	return n
}

// Report is the outcome of extracting a set of APIs, in configuration order.
// One failing API never stops the others.
type Report struct {
	Results []Result
	// Lists holds the version list of each versioned API.
	Lists []VersionList
	// Names holds the name of each API, in the order of the tables given to
	// ExtractAPIs: the name its files are written under, which for a fetched
	// Rust crate comes from its Cargo.toml.
	Names []string
}

// Files returns the file of every API that produced one, including APIs that
// failed on their diagnostics.
func (r *Report) Files() []schema.File {
	files := make([]schema.File, 0, len(r.Results))
	for _, res := range r.Results {
		if res.File != nil {
			files = append(files, *res.File)
		}
	}
	return files
}

// Failures returns the results of the APIs that failed.
func (r *Report) Failures() []Result {
	var failed []Result
	for _, res := range r.Results {
		if res.Failed() {
			failed = append(failed, res)
		}
	}
	return failed
}

// Err is nil when every API succeeded, and otherwise joins the failure of
// each failed API; every one names its API and the cause.
func (r *Report) Err() error {
	var errs []error
	for _, res := range r.Results {
		if res.Err != nil {
			errs = append(errs, res.Err)
		}
	}
	return errors.Join(errs...)
}

// Write writes the files of the APIs that produced one to dir and returns the
// paths written. An API whose extraction failed outright has no file.
//
// An unversioned API is written to dir as <name>.docs.json. Each version of a
// versioned API is written to dir/<name>/<version>/, and its list to
// dir/<name>.versions.json, naming the versions that were written.
func (r *Report) Write(dir string) ([]string, error) {
	var written []string
	done := map[string][]string{}
	for _, res := range r.Results {
		if res.File == nil {
			continue
		}
		target := dir
		if res.Version != "" {
			target = filepath.Join(dir, res.Name, res.Version)
			done[res.Name] = append(done[res.Name], res.Version)
		}
		paths, err := WriteFile(*res.File, target)
		if err != nil {
			return written, fmt.Errorf("write api %q: %w", res.label(), err)
		}
		written = append(written, paths...)
	}
	for _, list := range r.Lists {
		kept := list
		kept.Versions = nil
		for _, v := range list.Versions {
			if slices.Contains(done[list.Name], v.Slug) {
				kept.Versions = append(kept.Versions, v)
			}
		}
		if len(kept.Versions) == 0 {
			continue
		}
		kept.Latest = latestSlug(kept.Versions)
		path, err := writeVersionList(kept, dir)
		if err != nil {
			return written, fmt.Errorf("write the versions of api %q: %w", list.Name, err)
		}
		written = append(written, path)
	}
	return written, nil
}

// WriteSummary prints what happened to each API and every diagnostic and
// failure, so nothing a run noticed is lost in the log above it. It prints
// nothing when there are no APIs.
func (r *Report) WriteSummary(w io.Writer) {
	if len(r.Results) == 0 {
		return
	}
	var extracted, cached, failed, warnings, errs int
	for _, res := range r.Results {
		switch {
		case res.Failed():
			failed++
		case res.Cached:
			cached++
		default:
			extracted++
		}
		warnings += res.Count(schema.LevelWarning)
		errs += res.Count(schema.LevelError)
	}
	fmt.Fprintf(w, "docyard: %s: %d extracted, %d from cache, %d failed, %s, %s\n",
		plural(len(r.Results), "API"), extracted, cached, failed,
		plural(warnings, "warning"), plural(errs, "error"))
	for _, res := range r.Results {
		if res.Err != nil {
			fmt.Fprintf(w, "docyard: %s: FAILED: %s\n", res.label(), indent(causeOf(res)))
		}
		if res.File == nil {
			continue
		}
		for _, d := range res.File.Diagnostics {
			if d.Level == schema.LevelInfo {
				continue
			}
			fmt.Fprintf(w, "docyard: %s: %s%s: %s\n", res.label(), d.Level, location(d), indent(d.Message))
		}
	}
}

// causeOf is the failure message without the "api name (language)" prefix that
// WriteSummary already prints as the line's subject.
func causeOf(res Result) string {
	prefix := failurePrefix(res.label(), res.Language) + ": "
	return strings.TrimPrefix(res.Err.Error(), prefix)
}

func location(d schema.Diagnostic) string {
	switch {
	case d.File != "" && d.Line > 0:
		return fmt.Sprintf(" (%s:%d)", d.File, d.Line)
	case d.File != "":
		return fmt.Sprintf(" (%s)", d.File)
	}
	return ""
}

func plural(n int, noun string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", noun)
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

// indent shifts the continuation lines of a multi-line message under its first.
func indent(msg string) string {
	return strings.ReplaceAll(strings.TrimRight(msg, "\n"), "\n", "\n    ")
}

func failurePrefix(name, language string) string {
	return fmt.Sprintf("api %q (%s)", name, language)
}

// ExtractAPIs extracts every API, resolving relative paths against root. A
// remote source is fetched first, and a versioned API is extracted once per
// version. An API that fails does not stop the others; its failure is in the
// Report. Unchanged APIs come from the cache when opts.CacheDir is set.
func ExtractAPIs(apis []config.API, root string, opts Options) *Report {
	report := &Report{Results: make([]Result, 0, len(apis))}
	logf := func(format string, args ...any) {
		if opts.Log != nil {
			fmt.Fprintf(opts.Log, "docyard: "+format+"\n", args...)
		}
	}
	var store *cache
	if opts.CacheDir != "" {
		store = &cache{dir: filepath.Join(opts.CacheDir, "api")}
		if opts.CacheScope != "" {
			store.dir = filepath.Join(opts.CacheDir, "scopes", filepath.Base(opts.CacheScope))
		}
	}
	entries := map[string]bool{}
	owner := map[string]string{}
	// complete is false once an API could not be planned: its cache entries
	// are not known, so none is pruned in this run.
	complete := true
	for _, api := range apis {
		var pin *lock.Entry
		if e, ok := opts.Pins[PinKey(api)]; ok && pinMatches(api, e) {
			pin = &e
		}
		jobs, list, err := plan(api, root, opts.SourceDir, opts.Rev, pin)
		if err == nil && opts.Top != "" {
			err = limitTsconfigSearch(jobs, opts.Top)
		}
		if err != nil {
			complete = false
			name := api.EffectiveName()
			report.Names = append(report.Names, name)
			report.Results = append(report.Results, Result{
				Name: name, Language: api.Language,
				Err: fmt.Errorf("%s: %w", failurePrefix(name, api.Language), err),
			})
			logf("%s failed", name)
			continue
		}
		name := jobs[0].name
		report.Names = append(report.Names, name)
		if first, dup := owner[strings.ToLower(name)]; dup {
			complete = false
			err := fmt.Errorf("the name is already used by api %q; every API needs its own name", first)
			report.Results = append(report.Results, Result{
				Name: name, Language: api.Language,
				Err: fmt.Errorf("%s: %w", failurePrefix(name, api.Language), err),
			})
			logf("%s failed", name)
			continue
		}
		owner[strings.ToLower(name)] = name
		if list != nil {
			report.Lists = append(report.Lists, *list)
		}
		for _, j := range jobs {
			entries[j.entry] = true
			report.Results = append(report.Results, runJob(j, store, opts, logf))
		}
	}
	if store != nil && complete {
		store.prune(entries)
	}
	return report
}

// extractJob extracts the API of a job. Tests replace it.
var extractJob = extractAPI

// runJob extracts one API or one version of it, from the cache when its
// inputs are unchanged.
func runJob(j job, store *cache, opts Options, logf func(string, ...any)) Result {
	res := Result{Name: j.name, Language: j.api.Language, Version: j.slug}
	label := res.label()
	fail := func(err error) Result {
		res.Err = fmt.Errorf("%s: %w", failurePrefix(label, j.api.Language), err)
		logf("%s failed", label)
		return res
	}
	if j.err != nil {
		return fail(j.err)
	}
	var key string
	if store != nil {
		var err error
		if key, err = cacheKey(j.api, j.root, j.rev); err != nil {
			// A key that cannot be computed means the inputs are not known,
			// and an unknown input must not be treated as unchanged.
			logf("%s is not cached: %v", label, err)
			key = ""
		}
	}
	if key != "" {
		if f, ok := store.load(j.entry, j.name, key); ok {
			res.File, res.Cached = f, true
		}
	}
	if res.File == nil {
		logf("extracting %s (%s)", label, j.api.Language)
		var buildDir string
		if opts.CacheDir != "" {
			buildDir = filepath.Join(opts.CacheDir, "build")
		}
		f, err := extractJob(j.api, j.root, buildDir, j.rev)
		if err != nil {
			if j.pinned != "" {
				err = fmt.Errorf("%w; %s", err, j.pinned)
			}
			return fail(err)
		}
		f.Name = j.name
		res.File = f
		// A file with errors is a partial result, often of a condition that
		// passes (a file being edited); it is never reused.
		if key != "" && res.Count(schema.LevelError) == 0 {
			store.save(j.entry, key, f)
		}
	}

	if cause := diagnosticFailure(res, opts.Strict); cause != "" {
		// Errors are problems the extractor found in the pinned tree, which
		// another pin may fix; warnings that fail only in strict mode get no hint.
		if j.pinned != "" && res.Count(schema.LevelError) > 0 {
			cause += "; " + j.pinned
		}
		res.Err = fmt.Errorf("%s: %s", failurePrefix(label, j.api.Language), cause)
	}
	switch {
	case res.Failed():
		logf("%s failed", label)
	case res.Cached:
		logf("%s unchanged, using the cached extraction (%d items)", label, len(res.File.Items))
	default:
		logf("extracted %s (%d items)", label, len(res.File.Items))
	}
	return res
}

// diagnosticFailure explains why an extracted file counts as failed, or
// returns "". Errors always fail it; warnings do in strict mode. The first
// diagnostics are quoted, so the error alone says what went wrong.
func diagnosticFailure(res Result, strict bool) string {
	var failing []schema.Diagnostic
	for _, d := range res.File.Diagnostics {
		if d.Level == schema.LevelError || (strict && d.Level == schema.LevelWarning) {
			failing = append(failing, d)
		}
	}
	if len(failing) == 0 {
		return ""
	}
	errs, warns := res.Count(schema.LevelError), res.Count(schema.LevelWarning)
	what := plural(errs, "error")
	if strict && warns > 0 {
		what += " and " + plural(warns, "warning") + " (strict mode)"
	}
	const quoted = 3
	var lines []string
	for i, d := range failing {
		if i == quoted {
			lines = append(lines, fmt.Sprintf("and %d more", len(failing)-quoted))
			break
		}
		lines = append(lines, fmt.Sprintf("%s%s: %s", d.Level, location(d), firstLine(d.Message)))
	}
	return what + " reported: " + strings.Join(lines, "; ")
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	return line
}

// PruneStale removes from dir the docs files, version lists, version
// directories, and the OpenAPI spec copies they name, that are not in keep. A
// directory the build fills on every run would otherwise keep serving an API
// or a version that was removed from the configuration. keep holds the paths
// Report.Write returned. Only the directories of versioned APIs (those with a
// <name>.versions.json beside them) are pruned; any other directory, such as
// those of past site versions (named "@<version>"), is left alone.
func PruneStale(dir string, keep []string) error {
	kept := make(map[string]bool, len(keep))
	for _, p := range keep {
		kept[filepath.Clean(p)] = true
	}
	return prune(dir, kept, true)
}

func prune(dir string, kept map[string]bool, top bool) error {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, e := range entries {
		path := filepath.Join(dir, e.Name())
		if e.IsDir() {
			// A versioned API's directory has its list beside it. The list is
			// read before it is pruned, since a directory sorts before it.
			if top {
				if _, err := os.Stat(path + ".versions.json"); err != nil {
					continue
				}
			}
			if !holdsKept(path, kept) {
				if err := os.RemoveAll(path); err != nil {
					return err
				}
				continue
			}
			if err := prune(path, kept, false); err != nil {
				return err
			}
			continue
		}
		if kept[path] {
			continue
		}
		if strings.HasSuffix(e.Name(), ".versions.json") {
			if err := os.Remove(path); err != nil {
				return err
			}
			continue
		}
		if !strings.HasSuffix(e.Name(), ".docs.json") {
			continue
		}
		// The spec copy beside a stale file is named by the file itself.
		if b, err := os.ReadFile(path); err == nil {
			var head struct {
				Spec string `json:"spec"`
			}
			if json.Unmarshal(b, &head) == nil && head.Spec != "" {
				spec := filepath.Join(dir, filepath.Base(head.Spec))
				if !kept[spec] {
					if err := os.Remove(spec); err != nil && !errors.Is(err, os.ErrNotExist) {
						return err
					}
				}
			}
		}
		if err := os.Remove(path); err != nil {
			return err
		}
	}
	return nil
}

// holdsKept reports whether a kept path lies inside dir.
func holdsKept(dir string, kept map[string]bool) bool {
	prefix := dir + string(filepath.Separator)
	for p := range kept {
		if strings.HasPrefix(p, prefix) {
			return true
		}
	}
	return false
}
