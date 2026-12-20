package deps

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/gittest"
	"github.com/docyard-project/docyard/packages/docyard/internal/lock"
	"github.com/docyard-project/docyard/packages/docyard/internal/source"
)

// designFiles are the files of a design repository.
var designFiles = map[string]string{
	"brand/DESIGN.md": "# Brand\n",
	"brand/extra.css": "a { color: red }\n",
	"README.md":       "the brand\n",
}

// designRepo makes a repository holding a design, tagged design-v1.
func designRepo(t *testing.T) *gittest.Repo {
	t.Helper()
	r := gittest.New(t, designFiles)
	r.Tag(t, "design-v1")
	return r
}

// designProject writes a docyard.toml whose site.design is design, and returns
// a function that loads the project, since Resolve rewrites the design,
// and the default lock path.
func designProject(t *testing.T, design string) (load func() *config.Project, path string) {
	t.Helper()
	root := t.TempDir()
	toml := filepath.Join(root, config.Filenames[0])
	setDesign(t, toml, design)
	load = func() *config.Project {
		t.Helper()
		p, err := config.Resolve(config.Source{ConfigPath: toml, Dir: root})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	return load, DefaultLockPath(toml)
}

func setDesign(t *testing.T, toml, design string) {
	t.Helper()
	if err := os.WriteFile(toml, []byte("[site]\ndesign = \""+design+"\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// gitOptions are the options of a test in mode, with its own source cache.
func gitOptions(path string, mode Mode, cache string) Options {
	o, _ := options(path, mode, "1.0.8")
	o.SourceDir = cache
	return o
}

func wantContains(t *testing.T, err error, parts ...string) {
	t.Helper()
	if err == nil {
		t.Fatalf("got no error, want one containing %q", parts)
	}
	for _, p := range parts {
		if !strings.Contains(err.Error(), p) {
			t.Errorf("error %q does not contain %q", err, p)
		}
	}
}

func noCalls(t *testing.T, log string) {
	t.Helper()
	if calls := gittest.Calls(t, log); len(calls) != 0 {
		t.Errorf("git ran: %q", calls)
	}
}

// wantDesignIn checks that the project's design is the DESIGN.md of the tree
// in dir, with the design's stylesheet beside it.
func wantDesignIn(t *testing.T, p *config.Project, dir string) {
	t.Helper()
	design := p.Config.Site.Design
	if want := filepath.Join(dir, "brand", "DESIGN.md"); design != want {
		t.Fatalf("site.design is %q, want %q", design, want)
	}
	if _, err := os.Stat(design); err != nil {
		t.Errorf("site.design: %v", err)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(design), "extra.css")); err != nil {
		t.Errorf("extra.css: %v", err)
	}
}

// cachedTree is the directory of commit of r in cache.
func cachedTree(t *testing.T, r *gittest.Repo, commit, cache string) string {
	t.Helper()
	f, ok := source.CachedGit(source.Spec{Kind: source.KindGit, URL: r.URL()}, commit, cache)
	if !ok {
		t.Fatalf("commit %s is not in the cache %s", commit, cache)
	}
	return f.Top
}

func TestWriteModeLocksAGitDesign(t *testing.T) {
	r := designRepo(t)
	src := r.Src() + "@design-v1#brand/DESIGN.md"
	load, path := designProject(t, src)
	cache := t.TempDir()
	p := load()
	res, err := Resolve(p, gitOptions(path, Write, cache))
	if err != nil {
		t.Fatal(err)
	}
	want := lock.Entry{Src: src, URL: r.URL(), Ref: "refs/tags/design-v1", Commit: r.Head()}
	if got := readLock(t, path).Sources["design"]; !reflect.DeepEqual(got, want) {
		t.Errorf("design entry\n got %+v\nwant %+v", got, want)
	}
	if !res.Wrote {
		t.Error("the lock was not written")
	}
	tree := cachedTree(t, r, r.Head(), cache)
	wantDesignIn(t, p, tree)
	wantOrigins := []Origin{{Role: "design", Src: src, Commit: r.Head(), Keys: []string{"site.design"}}}
	if !reflect.DeepEqual(res.Origins, wantOrigins) {
		t.Errorf("origins\n got %+v\nwant %+v", res.Origins, wantOrigins)
	}
}

// Lock fetches the tree too, so a later offline build finds it.
func TestLockFetchesTheDesign(t *testing.T) {
	r := designRepo(t)
	load, path := designProject(t, r.Src()+"@design-v1#brand/DESIGN.md")
	cache := t.TempDir()
	if _, err := Lock(load(), gitOptions(path, Write, cache)); err != nil {
		t.Fatal(err)
	}
	cachedTree(t, r, r.Head(), cache)

	log := gittest.Failing(t)
	p := load()
	if _, err := Resolve(p, gitOptions(path, Offline, cache)); err != nil {
		t.Fatal(err)
	}
	wantDesignIn(t, p, cachedTree(t, r, r.Head(), cache))
	noCalls(t, log)
}

func TestLockedBuildIgnoresAMovedTag(t *testing.T) {
	r := designRepo(t)
	old := r.Head()
	load, path := designProject(t, r.Src()+"@design-v1#brand/DESIGN.md")
	cache := t.TempDir()
	if _, err := Resolve(load(), gitOptions(path, Write, cache)); err != nil {
		t.Fatal(err)
	}
	r.Commit(t, map[string]string{"brand/extra.css": "a { color: blue }\n"})
	r.Tag(t, "design-v1")

	log := gittest.Failing(t)
	for _, mode := range []Mode{Locked, Write} {
		p := load()
		if _, err := Resolve(p, gitOptions(path, mode, cache)); err != nil {
			t.Fatalf("mode %d: %v", mode, err)
		}
		wantDesignIn(t, p, cachedTree(t, r, old, cache))
		if got := readLock(t, path).Sources["design"].Commit; got != old {
			t.Errorf("mode %d: the lock moved to %s, want %s", mode, got, old)
		}
	}
	noCalls(t, log)
}

func TestUpdateMovesAMovedTag(t *testing.T) {
	r := designRepo(t)
	load, path := designProject(t, r.Src()+"@design-v1#brand/DESIGN.md")
	cache := t.TempDir()
	if _, err := Lock(load(), gitOptions(path, Write, cache)); err != nil {
		t.Fatal(err)
	}
	moved := r.Commit(t, map[string]string{"brand/extra.css": "a { color: blue }\n"})
	r.Tag(t, "design-v1")

	p := load()
	res, err := Update(p, []string{"design"}, gitOptions(path, Write, cache))
	if err != nil {
		t.Fatal(err)
	}
	if got := readLock(t, path).Sources["design"].Commit; got != moved {
		t.Errorf("the lock names %s, want the moved tag's %s", got, moved)
	}
	if !res.Wrote {
		t.Error("the lock was not written")
	}
	wantDesignIn(t, p, cachedTree(t, r, moved, cache))
}

// A design pinned to a commit in docyard.toml never moves.
func TestUpdateKeepsAnExplicitCommit(t *testing.T) {
	r := designRepo(t)
	pinned := r.Head()
	load, path := designProject(t, r.Src()+"@"+pinned+"#brand/DESIGN.md")
	cache := t.TempDir()
	if _, err := Lock(load(), gitOptions(path, Write, cache)); err != nil {
		t.Fatal(err)
	}
	r.Commit(t, map[string]string{"brand/extra.css": "a { color: blue }\n"})

	log := gittest.Failing(t)
	for _, names := range [][]string{{"design"}, nil} {
		if _, err := Update(load(), names, gitOptions(path, Write, cache)); err != nil {
			t.Fatal(err)
		}
		e := readLock(t, path).Sources["design"]
		if e.Commit != pinned || e.Ref != "" {
			t.Errorf("update %q: the entry is %+v, want commit %s and no ref", names, e, pinned)
		}
	}
	noCalls(t, log)
}

func TestOfflineNeedsTheCachedCommit(t *testing.T) {
	r := designRepo(t)
	src := r.Src() + "@design-v1#brand/DESIGN.md"
	load, path := designProject(t, src)
	if _, err := Lock(load(), gitOptions(path, Write, t.TempDir())); err != nil {
		t.Fatal(err)
	}

	log := gittest.Failing(t)
	_, err := Resolve(load(), gitOptions(path, Offline, t.TempDir()))
	wantError(t, err, "site.design: commit "+r.Head()[:12]+" of "+src+" is not in the source cache; "+
		"run docyard lock with network access, or pass --source design=<dir>")
	noCalls(t, log)
}

// workCopy writes the design's files into a new directory, as a working copy
// of the repository.
func workCopy(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestSourceDirectoryReplacesTheTree(t *testing.T) {
	r := designRepo(t)
	src := r.Src() + "@design-v1#brand/DESIGN.md"
	load, path := designProject(t, src)
	if _, err := Lock(load(), gitOptions(path, Write, t.TempDir())); err != nil {
		t.Fatal(err)
	}
	work := workCopy(t, designFiles)

	log := gittest.Failing(t)
	cache := t.TempDir()
	o := gitOptions(path, Offline, cache)
	o.Sources = map[string]string{"design": work}
	p := load()
	res, err := Resolve(p, o)
	if err != nil {
		t.Fatal(err)
	}
	wantDesignIn(t, p, work)
	want := []Origin{{Role: "design", Src: src, Commit: r.Head(), Dir: work, Keys: []string{"site.design"}}}
	if !reflect.DeepEqual(res.Origins, want) {
		t.Errorf("origins\n got %+v\nwant %+v", res.Origins, want)
	}
	noCalls(t, log)
	if entries, _ := os.ReadDir(cache); len(entries) != 0 {
		t.Errorf("the source cache holds %v", entries)
	}
}

func TestSourceDirectoryNeedsTheDesign(t *testing.T) {
	r := designRepo(t)
	load, path := designProject(t, r.Src()+"@design-v1#brand/DESIGN.md")
	if _, err := Lock(load(), gitOptions(path, Write, t.TempDir())); err != nil {
		t.Fatal(err)
	}
	work := workCopy(t, map[string]string{"README.md": "no design\n"})
	o := gitOptions(path, Offline, t.TempDir())
	o.Sources = map[string]string{"design": work}
	_, err := Resolve(load(), o)
	wantError(t, err, "site.design: --source design="+work+" has no brand/DESIGN.md")
}

// With --source in Write mode, the entry is still resolved, so the lock is
// complete, but nothing is fetched.
func TestWriteModeLocksADesignFromASourceDirectory(t *testing.T) {
	r := designRepo(t)
	load, path := designProject(t, r.Src()+"@design-v1#brand/DESIGN.md")
	cache := t.TempDir()
	o := gitOptions(path, Write, cache)
	work := workCopy(t, designFiles)
	o.Sources = map[string]string{"design": work}
	p := load()
	if _, err := Resolve(p, o); err != nil {
		t.Fatal(err)
	}
	if got := readLock(t, path).Sources["design"].Commit; got != r.Head() {
		t.Errorf("the lock names %q, want %s", got, r.Head())
	}
	wantDesignIn(t, p, work)
	if entries, _ := os.ReadDir(cache); len(entries) != 0 {
		t.Errorf("the source cache holds %v", entries)
	}
}

func TestSourceDirectoryForAnUnusedRole(t *testing.T) {
	load, path := designProject(t, "pontoon")
	o := gitOptions(path, Write, t.TempDir())
	o.Sources = map[string]string{"design": t.TempDir()}
	_, err := Resolve(load(), o)
	wantError(t, err, "--source design: site.design is not a git source, so there is no tree to replace")
}

func TestLockedModeRefusesAStaleDesign(t *testing.T) {
	r := designRepo(t)
	src := r.Src() + "@design-v1#brand/DESIGN.md"
	load, path := designProject(t, src)
	cache := t.TempDir()
	if _, err := Lock(load(), gitOptions(path, Write, cache)); err != nil {
		t.Fatal(err)
	}
	changed := r.Src() + "@design-v2#brand/DESIGN.md"
	setDesign(t, load().ConfigPath, changed)

	log := gittest.Failing(t)
	_, err := Resolve(load(), gitOptions(path, Locked, cache))
	wantError(t, err, "docyard.lock: design is out of date (src changed from "+src+" to "+changed+"); run docyard lock")
	noCalls(t, log)
}

// A changed #path in the same commit uses the cached tree, which must hold it.
func TestCachedTreeNeedsTheDesign(t *testing.T) {
	r := designRepo(t)
	load, path := designProject(t, r.Src()+"@design-v1#brand/DESIGN.md")
	cache := t.TempDir()
	if _, err := Lock(load(), gitOptions(path, Write, cache)); err != nil {
		t.Fatal(err)
	}
	other := r.Src() + "@design-v1#brand/OTHER.md"
	setDesign(t, load().ConfigPath, other)
	_, err := Resolve(load(), gitOptions(path, Write, cache))
	wantError(t, err, "site.design: "+other+" at "+r.Head()+" has no brand/OTHER.md")
}

// A fetched tree without the #path fails with the fetch's message.
func TestFetchedTreeNeedsTheDesign(t *testing.T) {
	r := designRepo(t)
	load, path := designProject(t, r.Src()+"@design-v1#brand/OTHER.md")
	_, err := Resolve(load(), gitOptions(path, Write, t.TempDir()))
	wantContains(t, err, "site.design: ", "does not contain brand/OTHER.md")
}

func TestWriteModeNamesAMissingTag(t *testing.T) {
	r := designRepo(t)
	load, path := designProject(t, r.Src()+"@nope#brand/DESIGN.md")
	_, err := Resolve(load(), gitOptions(path, Write, t.TempDir()))
	wantContains(t, err, "site.design: ", `has no tag or branch "nope"`)
	if _, statErr := os.Stat(path); statErr == nil {
		t.Error("a lock was written")
	}
}

// A commit edited by hand in the lock is never looked up as a ref.
func TestLockedModeRefusesAShortCommit(t *testing.T) {
	r := designRepo(t)
	src := r.Src() + "@design-v1#brand/DESIGN.md"
	load, path := designProject(t, src)
	seed(t, path, "1.0.8", map[string]lock.Entry{
		"design": {Src: src, URL: r.URL(), Ref: "refs/tags/design-v1", Commit: r.Head()[:12]},
	})
	log := gittest.Failing(t)
	_, err := Resolve(load(), gitOptions(path, Locked, t.TempDir()))
	wantError(t, err, `docyard.lock: design is out of date (commit "`+r.Head()[:12]+
		`" is not 40 hex digits); run docyard lock`)
	noCalls(t, log)
}

func TestPeekModeLeavesAGitDesignAlone(t *testing.T) {
	r := designRepo(t)
	src := r.Src() + "@design-v1#brand/DESIGN.md"
	load, path := designProject(t, src)
	log := gittest.Failing(t)
	p := load()
	res, err := Resolve(p, gitOptions(path, Peek, t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	if p.Config.Site.Design != src || len(res.Origins) != 0 {
		t.Errorf("site.design %q, origins %+v; want %q and none", p.Config.Site.Design, res.Origins, src)
	}
	noCalls(t, log)
}

func TestParseSources(t *testing.T) {
	dir := t.TempDir()
	got, err := ParseSources([]string{"design=" + dir, "family=" + dir})
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string]string{"design": dir, "family": dir}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	if err := os.Mkdir(filepath.Join(dir, "work"), 0o755); err != nil {
		t.Fatal(err)
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	rel, err := filepath.Rel(wd, filepath.Join(dir, "work"))
	if err != nil {
		t.Fatal(err)
	}
	got, err = ParseSources([]string{"design=" + rel})
	if err != nil || got["design"] != filepath.Join(dir, "work") {
		t.Errorf("a relative directory: got %v, %v; want %s", got, err, filepath.Join(dir, "work"))
	}

	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, values := range [][]string{
		{"design"},
		{"api=" + dir},
		{"nope=" + dir},
		{"design=" + filepath.Join(dir, "missing")},
		{"design=" + file},
		{"design="},
		{"design=" + dir, "design=" + dir},
	} {
		_, err := ParseSources(values)
		wantContains(t, err, "--source "+values[len(values)-1])
	}
	_, err = ParseSources([]string{"nope=" + dir})
	wantContains(t, err, "the role is one of family, design, not nope")
}

// A locked build on a machine whose cache lacks the locked commit fetches
// that commit, even after the tag moved, and never looks the tag up.
func TestLockedBuildFetchesTheLockedCommitAfterTheTagMoved(t *testing.T) {
	r := designRepo(t)
	old := r.Head()
	load, path := designProject(t, r.Src()+"@design-v1#brand/DESIGN.md")
	if _, err := Lock(load(), gitOptions(path, Write, t.TempDir())); err != nil {
		t.Fatal(err)
	}
	r.Commit(t, map[string]string{"brand/extra.css": "a { color: blue }\n"})
	r.Tag(t, "design-v1")

	log := gittest.Recorder(t)
	cache := t.TempDir()
	p := load()
	if _, err := Resolve(p, gitOptions(path, Locked, cache)); err != nil {
		t.Fatal(err)
	}
	tree := cachedTree(t, r, old, cache)
	wantDesignIn(t, p, tree)
	css, err := os.ReadFile(filepath.Join(tree, "brand", "extra.css"))
	if err != nil {
		t.Fatal(err)
	}
	if want := designFiles["brand/extra.css"]; string(css) != want {
		t.Errorf("extra.css holds %q, want the locked commit's %q", css, want)
	}
	for _, call := range gittest.Calls(t, log) {
		// A call may start with -c options.
		if slices.Contains(strings.Fields(call), "ls-remote") {
			t.Errorf("git looked the tag up: %q", call)
		}
	}
}

// A #path naming a directory is not a DESIGN.md, in a fetched tree,
// a cached tree, or a --source directory.
func TestDesignPathNamingADirectory(t *testing.T) {
	r := gittest.New(t, map[string]string{"brand/DESIGN.md/inner.txt": "not a design\n"})
	r.Tag(t, "design-v1")
	src := r.Src() + "@design-v1#brand/DESIGN.md"
	load, path := designProject(t, src)
	cache := t.TempDir()
	want := "site.design: " + src + " at " + r.Head() + " has no brand/DESIGN.md"

	_, err := Resolve(load(), gitOptions(path, Write, cache))
	wantError(t, err, want)
	_, err = Resolve(load(), gitOptions(path, Write, cache))
	wantError(t, err, want)

	work := workCopy(t, map[string]string{"brand/DESIGN.md/inner.txt": "not a design\n"})
	o := gitOptions(path, Write, cache)
	o.Sources = map[string]string{"design": work}
	_, err = Resolve(load(), o)
	wantError(t, err, "site.design: --source design="+work+" has no brand/DESIGN.md")
}

// Outside locked mode, a commit edited by hand in the lock is resolved again.
func TestWriteModeRepinsAShortCommit(t *testing.T) {
	r := designRepo(t)
	src := r.Src() + "@design-v1#brand/DESIGN.md"
	load, path := designProject(t, src)
	seed(t, path, "1.0.8", map[string]lock.Entry{
		"design": {Src: src, URL: r.URL(), Ref: "refs/tags/design-v1", Commit: r.Head()[:12]},
	})
	cache := t.TempDir()
	p := load()
	res, err := Resolve(p, gitOptions(path, Write, cache))
	if err != nil {
		t.Fatal(err)
	}
	if got := readLock(t, path).Sources["design"].Commit; got != r.Head() {
		t.Errorf("the lock names %q, want %s", got, r.Head())
	}
	if !res.Wrote {
		t.Error("the lock was not written")
	}
	wantDesignIn(t, p, cachedTree(t, r, r.Head(), cache))
}

// Peek mode reads no tree, so a --source directory has nothing to replace.
func TestPeekModeRefusesASourceDirectory(t *testing.T) {
	r := designRepo(t)
	load, path := designProject(t, r.Src()+"@design-v1#brand/DESIGN.md")
	work := t.TempDir()
	o := gitOptions(path, Peek, t.TempDir())
	o.Sources = map[string]string{"design": work}
	_, err := Resolve(load(), o)
	wantError(t, err, "--source design="+work+": this command reads no source's tree, so there is nothing to replace")
}

// LockOnly checks the lock and reads no tree: not from the cache, not by fetching.
func TestLockOnlyReadsNoTree(t *testing.T) {
	r := designRepo(t)
	src := r.Src() + "@design-v1#brand/DESIGN.md"
	load, path := designProject(t, src)
	if _, err := Lock(load(), gitOptions(path, Write, t.TempDir())); err != nil {
		t.Fatal(err)
	}
	before := read(t, path)

	log := gittest.Failing(t)
	for _, mode := range []Mode{Write, Locked} {
		cache := t.TempDir()
		o := gitOptions(path, mode, cache)
		o.LockOnly = true
		p := load()
		res, err := Resolve(p, o)
		if err != nil {
			t.Fatalf("mode %d: %v", mode, err)
		}
		if p.Config.Site.Design != src || len(res.Origins) != 0 {
			t.Errorf("mode %d: site.design %q, origins %+v; want %q and none", mode, p.Config.Site.Design, res.Origins, src)
		}
		if entries, _ := os.ReadDir(cache); len(entries) != 0 {
			t.Errorf("mode %d: the source cache holds %v", mode, entries)
		}
	}
	noCalls(t, log)
	if after := read(t, path); string(after) != string(before) {
		t.Errorf("the lock changed:\n%s", after)
	}

	// Locked, it still fails on a stale entry.
	setDesign(t, load().ConfigPath, r.Src()+"@design-v2#brand/DESIGN.md")
	o := gitOptions(path, Locked, t.TempDir())
	o.LockOnly = true
	_, err := Resolve(load(), o)
	wantContains(t, err, "design is out of date")

	dir := t.TempDir()
	o.Sources = map[string]string{"design": dir}
	_, err = Resolve(load(), o)
	wantError(t, err, "--source design="+dir+": docyard deploy --no-build reads no source's tree, so there is nothing to replace")
}

// A git design's DESIGN.md, and the extra.css the theme reads beside it,
// stay inside the design's tree, also through a link.
func TestGitDesignStaysInsideItsTree(t *testing.T) {
	r := designRepo(t)
	src := r.Src() + "@design-v1#brand/DESIGN.md"
	load, path := designProject(t, src)
	if _, err := Lock(load(), gitOptions(path, Write, t.TempDir())); err != nil {
		t.Fatal(err)
	}
	outside := workCopy(t, map[string]string{"DESIGN.md": "# Elsewhere\n", "extra.css": "a { background: url(secret) }\n"})
	for _, c := range []struct {
		name, want string
	}{
		{"DESIGN.md", "brand/DESIGN.md leaves its repository"},
		{"extra.css", "extra.css beside brand/DESIGN.md leaves its repository"},
	} {
		t.Run(c.name, func(t *testing.T) {
			files := map[string]string{}
			for name, body := range designFiles {
				if name != "brand/"+c.name {
					files[name] = body
				}
			}
			work := workCopy(t, files)
			if err := os.Symlink(filepath.Join(outside, c.name), filepath.Join(work, "brand", c.name)); err != nil {
				t.Skipf("cannot make a symbolic link: %v", err)
			}
			o := gitOptions(path, Locked, t.TempDir())
			o.Sources = map[string]string{"design": work}
			_, err := Resolve(load(), o)
			wantError(t, err, "site.design: --source design="+work+": "+c.want)
		})
	}
}

// A locked commit that the repository no longer has, such as after a force
// push, cannot be fetched with any network access, so the error also names
// the update that moves the lock to a commit that exists.
func TestAFetchOfACommitGoneUpstreamNamesTheUpdate(t *testing.T) {
	r := designRepo(t)
	src := r.Src() + "@design-v1#brand/DESIGN.md"
	load, path := designProject(t, src)
	if _, err := Lock(load(), gitOptions(path, Write, t.TempDir())); err != nil {
		t.Fatal(err)
	}
	editLock(t, path, func(f *lock.File) {
		e := f.Sources["design"]
		e.Commit = strings.Repeat("0123456789", 4)
		f.Sources["design"] = e
	})
	_, err := Resolve(load(), gitOptions(path, Locked, t.TempDir()))
	if err == nil || !strings.HasPrefix(err.Error(), "site.design: ") ||
		!strings.HasSuffix(err.Error(), "; run docyard lock with network access, or pass --source design=<dir>, "+
			"or, if the commit no longer exists upstream, run docyard update design") {
		t.Errorf("got error %v, want the fetch's failure and every remedy", err)
	}
}

// A lock whose url names another repository than src is out of date, as the
// Nix module fetches the url: Locked and Offline modes refuse it, and
// docyard lock writes the url of src again.
func TestLockedModeRefusesAHandEditedURL(t *testing.T) {
	r := designRepo(t)
	load, path := designProject(t, r.Src()+"@design-v1#brand/DESIGN.md")
	cache := t.TempDir()
	if _, err := Lock(load(), gitOptions(path, Write, cache)); err != nil {
		t.Fatal(err)
	}
	f := readLock(t, path)
	e := f.Sources["design"]
	want := e.URL
	e.URL = "https://example.invalid/other"
	f.Sources["design"] = e
	if err := lock.Write(path, f); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []Mode{Locked, Offline} {
		_, err := Resolve(load(), gitOptions(path, mode, cache))
		wantError(t, err, "docyard.lock: design is out of date (url changed from \"https://example.invalid/other\" to \""+want+"\"); run docyard lock")
	}
	if _, err := Lock(load(), gitOptions(path, Write, cache)); err != nil {
		t.Fatal(err)
	}
	if got := readLock(t, path).Sources["design"]; got.URL != want || got.Commit != e.Commit {
		t.Errorf("docyard lock left %+v, want url %s at %s", got, want, e.Commit)
	}
}

// docyard lock repairs a url edited by hand without resolving the source
// again, so the commit stays where it was even when the branch has moved;
// a short commit is resolved again, to the branch's head.
func TestLockRepairsAURLAndKeepsTheCommit(t *testing.T) {
	r := designRepo(t)
	load, path := designProject(t, r.Src()+"#brand/DESIGN.md")
	cache := t.TempDir()
	if _, err := Lock(load(), gitOptions(path, Write, cache)); err != nil {
		t.Fatal(err)
	}
	locked := readLock(t, path).Sources["design"]
	moved := r.Commit(t, map[string]string{"brand/extra.css": "a { color: blue }\n"})

	edit := func(change func(e *lock.Entry)) {
		t.Helper()
		f := readLock(t, path)
		e := f.Sources["design"]
		change(&e)
		f.Sources["design"] = e
		if err := lock.Write(path, f); err != nil {
			t.Fatal(err)
		}
	}
	edit(func(e *lock.Entry) { e.URL = "https://example.invalid/other" })
	if _, err := Lock(load(), gitOptions(path, Write, cache)); err != nil {
		t.Fatal(err)
	}
	if got := readLock(t, path).Sources["design"]; !reflect.DeepEqual(got, locked) {
		t.Errorf("after a url repair the entry is %+v, want %+v", got, locked)
	}

	edit(func(e *lock.Entry) { e.Commit = e.Commit[:12] })
	if _, err := Lock(load(), gitOptions(path, Write, cache)); err != nil {
		t.Fatal(err)
	}
	if got := readLock(t, path).Sources["design"]; got.Commit != moved || got.URL != locked.URL {
		t.Errorf("after a short commit the entry is %+v, want %s at %s", got, locked.URL, moved)
	}
}
