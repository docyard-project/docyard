package deps

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/gittest"
	"github.com/docyard-project/docyard/packages/docyard/internal/lock"
)

const (
	// memberURL is the member's address, one of the root's sites.
	memberURL = "https://tue-p8n.github.io/deformops"
	// rootTable is the root's [family] table after its own keys.
	rootTable = `
[family.bar]
mark = "P8N"
label = "documentation"

[[family.sites]]
label = "DeformOps"
url = "https://tue-p8n.github.io/deformops/"

[[family.sites]]
label = "PTWM"
url = "https://tue-p8n.github.io/ptwm/"
`
)

// rootLock is a docyard.lock naming version, or no version when it is "".
func rootLock(version string) string {
	if version == "" {
		return "{\n  \"lockVersion\": 1,\n  \"sources\": {}\n}\n"
	}
	return "{\n  \"docyard\": \"" + version + "\",\n  \"lockVersion\": 1,\n  \"sources\": {}\n}\n"
}

// rootToml is a root's docyard.toml whose [family] also holds family.
func rootToml(family string) string {
	return "[site]\ntitle = \"P8N\"\nurl = \"https://tue-p8n.github.io\"\n" +
		"design = \"brand/DESIGN.md\"\nassets = \"public\"\nfavicon = \"/favicon.svg\"\n" +
		"\n[family]\n" + family + rootTable
}

// rootFiles are the files of a root below dir ("" for the top), with a
// docyard.lock naming version.
func rootFiles(dir, version string) map[string]string {
	files := map[string]string{
		"docyard.toml":       rootToml(""),
		"brand/DESIGN.md":    "---\nname: P8N\n---\n",
		"brand/extra.css":    "a { color: red }\n",
		"public/favicon.svg": "<svg/>",
		"docyard.lock":       rootLock(version),
	}
	if dir == "" {
		return files
	}
	out := map[string]string{"README.md": "the root\n"}
	for name, body := range files {
		out[dir+"/"+name] = body
	}
	return out
}

// rootRepo makes a root repository whose lock names version.
func rootRepo(t *testing.T, version string) *gittest.Repo {
	t.Helper()
	return gittest.New(t, rootFiles("", version))
}

// memberProject writes a member of root, and returns a function that loads
// it, since Resolve changes the project, and the default lock path.
func memberProject(t *testing.T, root string) (load func() *config.Project, path string) {
	t.Helper()
	dir := t.TempDir()
	toml := filepath.Join(dir, config.Filenames[0])
	body := "[site]\ntitle = \"DeformOps\"\nurl = \"" + memberURL + "\"\n\n[family]\nroot = \"" + root + "\"\n"
	if err := os.WriteFile(toml, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	load = func() *config.Project {
		t.Helper()
		p, err := config.Resolve(config.Source{ConfigPath: toml, Dir: dir})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	return load, DefaultLockPath(toml)
}

// versionOptions are the options of a test in mode as Docyard version, with
// its own source cache.
func versionOptions(path string, mode Mode, version, cache string) Options {
	o, _ := options(path, mode, version)
	o.SourceDir = cache
	return o
}

// lockMember locks the member as Docyard 1.1.0 and returns its source cache.
func lockMember(t *testing.T, load func() *config.Project, path string) string {
	t.Helper()
	cache := t.TempDir()
	if _, err := Lock(load(), versionOptions(path, Write, "1.1.0", cache)); err != nil {
		t.Fatal(err)
	}
	return cache
}

// editLock changes the lock at path with edit.
func editLock(t *testing.T, path string, edit func(*lock.File)) {
	t.Helper()
	f := readLock(t, path)
	edit(f)
	if err := lock.Write(path, f); err != nil {
		t.Fatal(err)
	}
}

func wantFollows(t *testing.T, path, version, commit string) {
	t.Helper()
	f := readLock(t, path)
	if f.Docyard != version || f.DocyardFollows != "family" {
		t.Errorf("the lock names Docyard %q following %q, want %q following family", f.Docyard, f.DocyardFollows, version)
	}
	if got := f.Sources["family"].Commit; got != commit {
		t.Errorf("the family entry is at %s, want %s", got, commit)
	}
}

func TestMemberLockFollowsTheRoot(t *testing.T) {
	r := rootRepo(t, "1.1.0")
	load, path := memberProject(t, r.Src())
	cache := t.TempDir()
	p := load()
	res, err := Resolve(p, versionOptions(path, Write, "1.1.0", cache))
	if err != nil {
		t.Fatal(err)
	}
	f := readLock(t, path)
	want := lock.Entry{Src: r.Src(), URL: r.URL(), Ref: "refs/heads/main", Commit: r.Head()}
	if got := f.Sources["family"]; !reflect.DeepEqual(got, want) {
		t.Errorf("family entry\n got %+v\nwant %+v", got, want)
	}
	wantFollows(t, path, "1.1.0", r.Head())
	if p.Family == nil || !p.Family.Member {
		t.Fatalf("the family view is %+v, want a member's", p.Family)
	}
	tree := cachedTree(t, r, r.Head(), cache)
	if want := filepath.Join(tree, "brand", "DESIGN.md"); p.Config.Site.Design != want {
		t.Errorf("site.design is %q, want %q", p.Config.Site.Design, want)
	}
	wantOrigins := []Origin{{Role: "family", Src: r.Src(), Commit: r.Head(), Keys: []string{
		"site.design", "site.favicon", "family.bar", "family.switcher", "family.sites",
	}}}
	if !reflect.DeepEqual(res.Origins, wantOrigins) {
		t.Errorf("origins\n got %+v\nwant %+v", res.Origins, wantOrigins)
	}
}

func TestMemberAtATagAndASubdirectory(t *testing.T) {
	r := gittest.New(t, rootFiles("site", "1.1.0"))
	r.Tag(t, "v1")
	src := r.Src() + "@v1#site"
	load, path := memberProject(t, src)
	cache := t.TempDir()
	p := load()
	if _, err := Resolve(p, versionOptions(path, Write, "1.1.0", cache)); err != nil {
		t.Fatal(err)
	}
	if e := readLock(t, path).Sources["family"]; e.Ref != "refs/tags/v1" || e.Commit != r.Head() || e.Src != src {
		t.Errorf("the family entry is %+v, want %s at refs/tags/v1", e, src)
	}
	wantFollows(t, path, "1.1.0", r.Head())
	tree := cachedTree(t, r, r.Head(), cache)
	if want := filepath.Join(tree, "site", "brand", "DESIGN.md"); p.Config.Site.Design != want {
		t.Errorf("site.design is %q, want %q", p.Config.Site.Design, want)
	}
}

func TestUpdateFamilyMovesTheVersionToo(t *testing.T) {
	r := rootRepo(t, "1.1.0")
	load, path := memberProject(t, r.Src())
	cache := lockMember(t, load, path)

	newer := r.Commit(t, map[string]string{"docyard.lock": rootLock("1.2.0")})
	if _, err := Update(load(), []string{"family"}, versionOptions(path, Write, "1.1.0", cache)); err != nil {
		t.Fatal(err)
	}
	wantFollows(t, path, "1.2.0", newer)

	// Without names, the version follows the root back as well.
	older := r.Commit(t, map[string]string{"docyard.lock": rootLock("1.0.0")})
	if _, err := Update(load(), nil, versionOptions(path, Write, "1.2.0", cache)); err != nil {
		t.Fatal(err)
	}
	wantFollows(t, path, "1.0.0", older)
}

func TestUpdateDocyardRefusesOnAMember(t *testing.T) {
	r := rootRepo(t, "1.1.0")
	load, path := memberProject(t, r.Src())
	cache := lockMember(t, load, path)
	before := read(t, path)
	// A development build gets the same answer, not the one about its version.
	for _, version := range []string{"1.2.0", "dev"} {
		_, err := Update(load(), []string{"docyard"}, versionOptions(path, Write, version, cache))
		wantError(t, err, "docyard.lock: the Docyard version follows the family root; run docyard update family to move both")
	}
	if after := read(t, path); string(after) != string(before) {
		t.Errorf("the lock changed:\n%s", after)
	}
}

func TestLockedMemberChecksTheCopy(t *testing.T) {
	r := rootRepo(t, "1.1.0")
	load, path := memberProject(t, r.Src())
	cache := lockMember(t, load, path)
	editLock(t, path, func(f *lock.File) { f.Docyard = "1.0.0" })

	// Two files are compared, so a development build checks it too.
	for _, version := range []string{"1.1.0", "dev"} {
		_, err := Resolve(load(), versionOptions(path, Locked, version, cache))
		wantError(t, err, "docyard.lock names Docyard 1.0.0, and the root's lock at "+r.Head()[:12]+" names 1.1.0; run docyard lock")
	}

	// Lock repairs the copy from the locked commit, not the root's newest.
	pinned := r.Head()
	r.Commit(t, map[string]string{"docyard.lock": rootLock("1.2.0")})
	res, err := Lock(load(), versionOptions(path, Write, "1.0.0", cache))
	if err != nil {
		t.Fatal(err)
	}
	if !res.Wrote {
		t.Error("the lock was not written")
	}
	wantFollows(t, path, "1.1.0", pinned)
	if _, err := Resolve(load(), versionOptions(path, Locked, "1.1.0", cache)); err != nil {
		t.Fatal(err)
	}

	_, err = Resolve(load(), versionOptions(path, Locked, "1.2.0", cache))
	wantError(t, err, "docyard.lock names Docyard 1.1.0, and this is 1.2.0; "+
		"install docyard@1.1.0, or run docyard update family to follow the root's newest commit")
}

func TestLockedMemberNeedsTheMarker(t *testing.T) {
	r := rootRepo(t, "1.1.0")
	load, path := memberProject(t, r.Src())
	cache := lockMember(t, load, path)
	editLock(t, path, func(f *lock.File) { f.DocyardFollows = "" })
	_, err := Resolve(load(), versionOptions(path, Locked, "1.1.0", cache))
	wantError(t, err, "docyard.lock: docyardFollows is out of date (missing); run docyard lock")

	if _, err := Lock(load(), versionOptions(path, Write, "1.1.0", cache)); err != nil {
		t.Fatal(err)
	}
	wantFollows(t, path, "1.1.0", r.Head())
}

// A site that leaves its family loses the marker, and keeps the version.
func TestLockClearsTheMarkerWithoutAFamily(t *testing.T) {
	for _, run := range []struct {
		name string
		call func(*config.Project, Options) (*Result, error)
	}{
		{"lock", Lock},
		{"update", func(p *config.Project, o Options) (*Result, error) { return Update(p, []string{}, o) }},
		{"write mode", Resolve},
	} {
		t.Run(run.name, func(t *testing.T) {
			p, path := project(t)
			seed(t, path, "1.0.0", nil)
			editLock(t, path, func(f *lock.File) { f.DocyardFollows = "family" })

			o, _ := options(path, Locked, "1.0.0")
			_, err := Resolve(p, o)
			wantError(t, err, "docyard.lock: docyardFollows is out of date (no longer used); run docyard lock")

			o, _ = options(path, Write, "1.0.0")
			if _, err := run.call(p, o); err != nil {
				t.Fatal(err)
			}
			if f := readLock(t, path); f.DocyardFollows != "" || f.Docyard != "1.0.0" {
				t.Errorf("the lock names Docyard %q following %q, want 1.0.0 following nothing", f.Docyard, f.DocyardFollows)
			}
		})
	}
}

func TestRootWithoutALock(t *testing.T) {
	files := rootFiles("", "1.1.0")
	delete(files, "docyard.lock")
	r := gittest.New(t, files)
	load, path := memberProject(t, r.Src())
	want := "family.root: " + r.Src() + " at " + r.Head()[:12] + " has no docyard.lock; run docyard lock in the root and push it"

	cache := t.TempDir()
	_, err := Lock(load(), versionOptions(path, Write, "1.1.0", cache))
	wantError(t, err, want)
	if _, statErr := os.Stat(path); statErr == nil {
		t.Error("a lock was written")
	}
	_, err = Resolve(load(), versionOptions(path, Write, "1.1.0", cache))
	wantError(t, err, want)

	seed(t, path, "1.1.0", map[string]lock.Entry{"family": {Src: r.Src(), URL: r.URL(), Ref: "refs/heads/main", Commit: r.Head()}})
	editLock(t, path, func(f *lock.File) { f.DocyardFollows = "family" })
	for _, mode := range []Mode{Locked, Offline} {
		_, err = Resolve(load(), versionOptions(path, mode, "1.1.0", cache))
		wantError(t, err, want)
	}
}

// A member reads only the root's lock to move, so it can follow a root whose
// [family] uses a key only the root's newer Docyard knows; the build that
// reads the root's docyard.toml is then the newer release's.
func TestUpdateFamilyToleratesANewerRootSchema(t *testing.T) {
	r := rootRepo(t, "1.1.0")
	load, path := memberProject(t, r.Src())
	cache := lockMember(t, load, path)

	newer := r.Commit(t, map[string]string{
		"docyard.toml": rootToml("future = 1\n"),
		"docyard.lock": rootLock("1.2.0"),
	})
	if _, err := Update(load(), []string{"family"}, versionOptions(path, Write, "1.1.0", cache)); err != nil {
		t.Fatal(err)
	}
	wantFollows(t, path, "1.2.0", newer)

	_, err := Resolve(load(), versionOptions(path, Write, "1.1.0", cache))
	wantContains(t, err, "family.root: "+r.Src()+" at "+newer[:12]+": ", "unknown keys: family.future")
}

func TestRootLockWithoutAVersion(t *testing.T) {
	r := rootRepo(t, "")
	load, path := memberProject(t, r.Src())
	cache := lockMember(t, load, path)
	wantFollows(t, path, "", r.Head())

	_, err := Resolve(load(), versionOptions(path, Locked, "1.1.0", cache))
	wantError(t, err, "docyard.lock names no Docyard version; "+
		"run docyard update docyard in the root, push it, and run docyard update family")

	o, log := options(path, Locked, "dev")
	o.SourceDir = cache
	if _, err := Resolve(load(), o); err != nil {
		t.Fatal(err)
	}
	if got, want := log.String(), "docyard: warning: a development build does not check the Docyard version in docyard.lock\n"; got != want {
		t.Errorf("log %q, want %q", got, want)
	}
}

func TestMemberOfflineWithASourceDirectory(t *testing.T) {
	r := rootRepo(t, "1.1.0")
	load, path := memberProject(t, r.Src())
	lockMember(t, load, path)
	work := workCopy(t, rootFiles("", "1.1.0"))

	log := gittest.Failing(t)
	cache := t.TempDir()
	o := versionOptions(path, Offline, "1.1.0", cache)
	o.Sources = map[string]string{"family": work}
	p := load()
	res, err := Resolve(p, o)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(work, "brand", "DESIGN.md"); p.Config.Site.Design != want {
		t.Errorf("site.design is %q, want %q", p.Config.Site.Design, want)
	}
	if len(res.Origins) != 1 || res.Origins[0].Dir != work {
		t.Errorf("origins %+v, want the family from %s", res.Origins, work)
	}
	noCalls(t, log)
	if entries, _ := os.ReadDir(cache); len(entries) != 0 {
		t.Errorf("the source cache holds %v", entries)
	}

	// The root's lock is the working copy's.
	writeFile(t, filepath.Join(work, "docyard.lock"), rootLock("1.2.0"))
	_, err = Resolve(load(), o)
	wantError(t, err, "docyard.lock names Docyard 1.1.0, and the lock in --source family="+work+" names 1.2.0; "+
		"run docyard lock, or push it and run docyard update family, or leave out --source family")
}

// A lock written with --source family= is the one written without it: the
// version is copied from the locked commit, never from the working copy,
// which supplies only the settings.
func TestSourceDirectoryLeavesTheVersionAlone(t *testing.T) {
	r := rootRepo(t, "1.1.0")
	load, path := memberProject(t, r.Src())
	cache := lockMember(t, load, path)
	before := read(t, path)
	work := workCopy(t, rootFiles("", "1.2.0"))

	o := versionOptions(path, Write, "1.1.0", cache)
	o.Sources = map[string]string{"family": work}
	if _, err := Lock(load(), o); err != nil {
		t.Fatal(err)
	}
	p := load()
	if _, err := Resolve(p, o); err != nil {
		t.Fatal(err)
	}
	if after := read(t, path); string(after) != string(before) {
		t.Errorf("the lock changed:\n%s", after)
	}
	if want := filepath.Join(work, "brand", "DESIGN.md"); p.Config.Site.Design != want {
		t.Errorf("site.design is %q, want %q", p.Config.Site.Design, want)
	}

	// A new entry takes the version at the commit it locks too.
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err := Resolve(load(), o); err != nil {
		t.Fatal(err)
	}
	if after := read(t, path); string(after) != string(before) {
		t.Errorf("the new lock is\n%s\nwant\n%s", after, before)
	}
}

func TestRootViewNeedsNoFetch(t *testing.T) {
	dir := t.TempDir()
	toml := filepath.Join(dir, config.Filenames[0])
	writeFile(t, toml, "[site]\ntitle = \"P8N\"\nurl = \"https://tue-p8n.github.io\"\n\n[family]\nswitcher = true\n"+rootTable)
	load := func() *config.Project {
		p, err := config.Resolve(config.Source{ConfigPath: toml, Dir: dir})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	path := DefaultLockPath(toml)
	log := gittest.Failing(t)
	for _, run := range []struct {
		name string
		call func(*config.Project, Options) (*Result, error)
	}{
		{"write mode", Resolve},
		{"lock", Lock},
		{"update", func(p *config.Project, o Options) (*Result, error) { return Update(p, nil, o) }},
	} {
		p := load()
		o, _ := options(path, Write, "1.1.0")
		if _, err := run.call(p, o); err != nil {
			t.Fatalf("%s: %v", run.name, err)
		}
		if p.Family == nil || p.Family.Member || !p.Family.Switcher || len(p.Family.Sites) != 2 {
			t.Errorf("%s: the family view is %+v, want the root's own", run.name, p.Family)
		}
	}
	noCalls(t, log)
	if f := readLock(t, path); len(f.Sources) != 0 || f.DocyardFollows != "" || f.Docyard != "1.1.0" {
		t.Errorf("the root's lock is %+v", f)
	}
}

// deploy --no-build in CI checks the member's own lock and reads no tree,
// so it needs no access to the root's repository.
func TestLockOnlyLockedMemberReadsNoTree(t *testing.T) {
	r := rootRepo(t, "1.1.0")
	load, path := memberProject(t, r.Src())
	lockMember(t, load, path)

	log := gittest.Failing(t)
	cache := t.TempDir()
	run := func(version string) error {
		o := versionOptions(path, Locked, version, cache)
		o.LockOnly = true
		_, err := Resolve(load(), o)
		return err
	}
	if err := run("1.1.0"); err != nil {
		t.Fatal(err)
	}
	wantError(t, run("1.2.0"), "docyard.lock names Docyard 1.1.0, and this is 1.2.0; "+
		"install docyard@1.1.0, or run docyard update family to follow the root's newest commit")
	editLock(t, path, func(f *lock.File) { f.DocyardFollows = "" })
	wantError(t, run("1.1.0"), "docyard.lock: docyardFollows is out of date (missing); run docyard lock")
	noCalls(t, log)
	if entries, _ := os.ReadDir(cache); len(entries) != 0 {
		t.Errorf("the source cache holds %v", entries)
	}
}

// deploy --no-build outside CI completes a member's lock, which needs the
// root's lock: the root's tree is the one it makes local.
func TestLockOnlyWriteFetchesTheRootForANewEntry(t *testing.T) {
	r := rootRepo(t, "1.1.0")
	load, path := memberProject(t, r.Src())
	cache := t.TempDir()
	o := versionOptions(path, Write, "1.2.0", cache)
	o.LockOnly = true
	p := load()
	res, err := Resolve(p, o)
	if err != nil {
		t.Fatal(err)
	}
	wantFollows(t, path, "1.1.0", r.Head())
	cachedTree(t, r, r.Head(), cache)
	if p.Config.Site.Design != "" || len(res.Origins) != 0 || p.Family != nil {
		t.Errorf("site.design %q, origins %+v, family %+v; want none of them", p.Config.Site.Design, res.Origins, p.Family)
	}

	// A current entry needs no tree.
	log := gittest.Failing(t)
	o.SourceDir = t.TempDir()
	if _, err := Resolve(load(), o); err != nil {
		t.Fatal(err)
	}
	noCalls(t, log)
}

// A member's own git design keeps its own entry; the version still follows
// the root.
func TestMemberWithAGitDesign(t *testing.T) {
	r := rootRepo(t, "1.1.0")
	d := designRepo(t)
	design := d.Src() + "@design-v1#brand/DESIGN.md"
	load, path := memberProject(t, r.Src())
	cfg := load().ConfigPath
	body := string(read(t, cfg))
	body = strings.Replace(body, "\n\n[family]", "\ndesign = \""+design+"\"\n\n[family]", 1)
	writeFile(t, cfg, body)

	cache := t.TempDir()
	p := load()
	res, err := Resolve(p, versionOptions(path, Write, "1.2.0", cache))
	if err != nil {
		t.Fatal(err)
	}
	f := readLock(t, path)
	if e := f.Sources["design"]; e.Src != design || e.Commit != d.Head() {
		t.Errorf("the design entry is %+v, want %s at %s", e, design, d.Head())
	}
	wantFollows(t, path, "1.1.0", r.Head())
	wantDesignIn(t, p, cachedTree(t, d, d.Head(), cache))
	if len(res.Origins) != 2 || res.Origins[0].Role != "family" || res.Origins[1].Role != "design" {
		t.Errorf("origins %+v, want family and design", res.Origins)
	}
	if keys := res.Origins[0].Keys; keys[0] == "site.design" {
		t.Errorf("the family supplied the design: %q", keys)
	}
}

// A root lock in a newer format, or with a field this Docyard does not
// know, says to upgrade Docyard, and names no path in the source cache.
func TestRootLockFromANewerDocyardNamesTheUpgrade(t *testing.T) {
	for _, c := range []struct{ name, lock, want string }{
		{"newer format", "{\n  \"lockVersion\": 2,\n  \"sources\": {}\n}\n",
			"docyard.lock: lockVersion 2 is not supported; this Docyard reads 1; upgrade Docyard to read it"},
		{"unknown field", "{\n  \"future\": 1,\n  \"lockVersion\": 1,\n  \"sources\": {}\n}\n",
			"docyard.lock: json: unknown field \"future\"; upgrade Docyard to read it, or repair the file in the root and push it"},
	} {
		t.Run(c.name, func(t *testing.T) {
			files := rootFiles("", "1.1.0")
			files["docyard.lock"] = c.lock
			r := gittest.New(t, files)
			load, path := memberProject(t, r.Src())
			cache := t.TempDir()
			want := "family.root: " + r.Src() + " at " + r.Head()[:12] + ": " + c.want
			for _, mode := range []Mode{Write, Locked} {
				o := versionOptions(path, mode, "1.1.0", cache)
				if mode == Locked {
					seed(t, path, "1.1.0", map[string]lock.Entry{"family": {Src: r.Src(), URL: r.URL(), Ref: "refs/heads/main", Commit: r.Head()}})
					editLock(t, path, func(f *lock.File) { f.DocyardFollows = "family" })
				}
				_, err := Resolve(load(), o)
				wantError(t, err, want)
			}
			_, err := Lock(load(), versionOptions(path, Write, "1.1.0", cache))
			wantError(t, err, want)
		})
	}
}

// A marker that holds another value is reported as found, not as missing.
func TestLockedMemberNamesAMarkerWithAnotherValue(t *testing.T) {
	r := rootRepo(t, "1.1.0")
	load, path := memberProject(t, r.Src())
	cache := lockMember(t, load, path)
	editLock(t, path, func(f *lock.File) { f.DocyardFollows = "root" })
	_, err := Resolve(load(), versionOptions(path, Locked, "1.1.0", cache))
	wantError(t, err, `docyard.lock: docyardFollows is out of date (found "root", want "family"); run docyard lock`)
}

// The error of a root that does not fit the member names the root's source
// and commit, as an error of reading the root does.
func TestInheritErrorsNameTheRootAndItsCommit(t *testing.T) {
	r := rootRepo(t, "1.1.0")
	load, path := memberProject(t, r.Src())
	cache := lockMember(t, load, path)
	cfg := load().ConfigPath
	writeFile(t, cfg, strings.Replace(string(read(t, cfg)), memberURL, "https://tue-p8n.github.io/elsewhere", 1))
	_, err := Resolve(load(), versionOptions(path, Write, "1.1.0", cache))
	wantContains(t, err, "family.root: "+r.Src()+" at "+r.Head()[:12]+": site.url: https://tue-p8n.github.io/elsewhere is not among the [[family.sites]]")
}

// The error of reading the root's file names the file within the root, and
// no path in the source cache.
func TestReadRootErrorsNameTheFileWithinTheRoot(t *testing.T) {
	files := rootFiles("", "1.1.0")
	files["docyard.toml"] = rootToml("future = 1\n")
	r := gittest.New(t, files)
	load, path := memberProject(t, r.Src())
	cache := t.TempDir()
	seed(t, path, "1.1.0", map[string]lock.Entry{"family": {Src: r.Src(), URL: r.URL(), Ref: "refs/heads/main", Commit: r.Head()}})
	editLock(t, path, func(f *lock.File) { f.DocyardFollows = "family" })
	_, err := Resolve(load(), versionOptions(path, Write, "1.1.0", cache))
	wantError(t, err, "family.root: "+r.Src()+" at "+r.Head()[:12]+": docyard.toml: unknown keys: family.future")
}

// update design reads the design again and repairs the copy of the version
// from the commit the entry pins, and leaves the family entry where it is.
func TestUpdateDesignLeavesTheFamilyEntry(t *testing.T) {
	r := rootRepo(t, "1.1.0")
	d := designRepo(t)
	design := d.Src() + "@design-v1#brand/DESIGN.md"
	load, path := memberProject(t, r.Src())
	cfg := load().ConfigPath
	writeFile(t, cfg, strings.Replace(string(read(t, cfg)), "\n\n[family]", "\ndesign = \""+design+"\"\n\n[family]", 1))
	cache := t.TempDir()
	if _, err := Lock(load(), versionOptions(path, Write, "1.1.0", cache)); err != nil {
		t.Fatal(err)
	}
	pinned := r.Head()
	wantFollows(t, path, "1.1.0", pinned)

	// The root moves on and the copy is edited, but only design is updated.
	r.Commit(t, map[string]string{"docyard.lock": rootLock("1.2.0")})
	editLock(t, path, func(f *lock.File) { f.Docyard = "0.9.0" })
	if _, err := Update(load(), []string{"design"}, versionOptions(path, Write, "1.1.0", cache)); err != nil {
		t.Fatal(err)
	}
	wantFollows(t, path, "1.1.0", pinned)
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
