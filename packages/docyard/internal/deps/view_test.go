package deps

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/gittest"
	"github.com/docyard-project/docyard/packages/docyard/internal/lock"
)

// A root shows its own [family] table and reads no lock: an unreadable one
// beside it changes nothing.
func TestFamilyViewOfARootReadsNoLock(t *testing.T) {
	dir := t.TempDir()
	toml := filepath.Join(dir, config.Filenames[0])
	writeFile(t, toml, "[site]\ntitle = \"P8N\"\nurl = \"https://tue-p8n.github.io\"\n\n[family]\nswitcher = true\n"+rootTable)
	path := DefaultLockPath(toml)
	writeFile(t, path, "not a lock\n")
	p, err := config.Resolve(config.Source{ConfigPath: toml, Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	log := gittest.Failing(t)
	o, out := options(path, Locked, "1.1.0")
	view, err := FamilyView(p, o)
	if err != nil {
		t.Fatal(err)
	}
	if view == nil || view.Member || !view.Switcher || view.Bar == nil || view.Bar.Mark != "P8N" || len(view.Sites) != 2 {
		t.Errorf("the view is %+v, want the root's own", view)
	}
	noCalls(t, log)
	if out.Len() != 0 {
		t.Errorf("it printed %q", out)
	}
	if got := string(read(t, path)); got != "not a lock\n" {
		t.Errorf("the lock changed to %q", got)
	}
}

// A site without [family] has no view.
func TestFamilyViewWithoutAFamily(t *testing.T) {
	dir := t.TempDir()
	toml := filepath.Join(dir, config.Filenames[0])
	writeFile(t, toml, "[site]\ntitle = \"Alone\"\n")
	p, err := config.Resolve(config.Source{ConfigPath: toml, Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	o, _ := options(DefaultLockPath(toml), Write, "1.1.0")
	view, err := FamilyView(p, o)
	if err != nil || view != nil {
		t.Errorf("got %+v, %v; want no view and no error", view, err)
	}
	if _, err := os.Stat(DefaultLockPath(toml)); err == nil {
		t.Error("it wrote docyard.lock")
	}
}

// A member's view comes from the root at the locked commit in the source
// cache. It runs no git, leaves the lock and the project as they were, and
// reads no other entry: it says nothing of an API source the lock does not
// pin, or of an entry the project no longer uses.
func TestFamilyViewOfAMemberReadsTheCache(t *testing.T) {
	r := rootRepo(t, "1.1.0")
	load, path := memberProject(t, r.Src())
	cache := lockMember(t, load, path)
	editLock(t, path, func(f *lock.File) {
		f.Sources["design"] = lock.Entry{Src: r.Src() + "#brand/DESIGN.md", URL: r.URL(), Ref: "HEAD", Commit: r.Head()}
	})
	before := read(t, path)
	// The root moves on; the view stays at the locked commit.
	r.Commit(t, map[string]string{"docyard.toml": strings.Replace(rootToml(""), `mark = "P8N"`, `mark = "P9N"`, 1)})
	toml := filepath.Join(filepath.Dir(path), config.Filenames[0])
	body := string(read(t, toml))
	writeFile(t, toml, body+"\n[[api]]\nlanguage = \"openapi\"\nname = \"pets\"\nsrc = \""+r.Src()+"@v1#pets.yaml\"\n")

	log := gittest.Failing(t)
	o, out := options(path, Locked, "1.1.0")
	o.SourceDir = cache
	p := load()
	view, err := FamilyView(p, o)
	if err != nil {
		t.Fatal(err)
	}
	if view == nil || !view.Member || view.Bar == nil || view.Bar.Mark != "P8N" || len(view.Sites) != 2 {
		t.Errorf("the view is %+v, want the root's bar at the locked commit", view)
	}
	noCalls(t, log)
	if out.Len() != 0 {
		t.Errorf("it printed %q", out)
	}
	if after := read(t, path); string(after) != string(before) {
		t.Errorf("the lock changed:\n%s", after)
	}
	if p.Family != nil || p.Config.Site.Design != "" || p.Config.Site.Favicon != "" {
		t.Errorf("the project changed: family %+v, design %q, favicon %q", p.Family, p.Config.Site.Design, p.Config.Site.Favicon)
	}
}

// Without the commit in the cache, the view fetches the locked commit,
// not the root's newest one.
func TestFamilyViewFetchesTheLockedCommit(t *testing.T) {
	r := rootRepo(t, "1.1.0")
	load, path := memberProject(t, r.Src())
	lockMember(t, load, path)
	before := read(t, path)
	r.Commit(t, map[string]string{"docyard.toml": strings.Replace(rootToml(""), `mark = "P8N"`, `mark = "P9N"`, 1)})

	o, _ := options(path, Write, "1.1.0")
	o.SourceDir = t.TempDir()
	view, err := FamilyView(load(), o)
	if err != nil {
		t.Fatal(err)
	}
	if view == nil || view.Bar == nil || view.Bar.Mark != "P8N" {
		t.Errorf("the view is %+v, want the bar at the locked commit", view)
	}
	if after := read(t, path); string(after) != string(before) {
		t.Errorf("the lock changed:\n%s", after)
	}
}

// A fetch of the locked commit that fails, such as one without network
// access, names the remedy.
func TestFamilyViewNamesTheRemedyForAFailedFetch(t *testing.T) {
	r := rootRepo(t, "1.1.0")
	load, path := memberProject(t, r.Src())
	lockMember(t, load, path)

	gittest.Failing(t)
	o, _ := options(path, Write, "1.1.0")
	o.SourceDir = t.TempDir()
	_, err := FamilyView(load(), o)
	if err == nil || !strings.HasPrefix(err.Error(), "family.root: ") ||
		!strings.HasSuffix(err.Error(), "; run docyard lock with network access, or pass --source family=<dir>, "+
			"or, if the commit no longer exists upstream, run docyard update family") {
		t.Errorf("got error %v, want the fetch's failure and the remedy", err)
	}
}

// --source family= replaces the locked tree, as in a build.
func TestFamilyViewFromASourceDirectory(t *testing.T) {
	r := rootRepo(t, "1.1.0")
	load, path := memberProject(t, r.Src())
	lockMember(t, load, path)
	files := rootFiles("", "1.1.0")
	files["docyard.toml"] = strings.Replace(files["docyard.toml"], `mark = "P8N"`, `mark = "Work"`, 1)
	work := workCopy(t, files)

	log := gittest.Failing(t)
	cache := t.TempDir()
	o, _ := options(path, Write, "1.1.0")
	o.SourceDir = cache
	o.Sources = map[string]string{"family": work}
	view, err := FamilyView(load(), o)
	if err != nil {
		t.Fatal(err)
	}
	if view == nil || view.Bar == nil || view.Bar.Mark != "Work" {
		t.Errorf("the view is %+v, want the bar of %s", view, work)
	}
	noCalls(t, log)
	if entries, _ := os.ReadDir(cache); len(entries) != 0 {
		t.Errorf("the source cache holds %v", entries)
	}
}

// A member's view needs its lock's family entry, and never writes the lock
// or resolves the root again to get one.
func TestFamilyViewNeedsTheFamilyEntry(t *testing.T) {
	r := rootRepo(t, "1.1.0")
	load, path := memberProject(t, r.Src())
	log := gittest.Failing(t)
	o, _ := options(path, Write, "1.1.0")
	o.SourceDir = t.TempDir()
	_, err := FamilyView(load(), o)
	wantError(t, err, "docyard.lock is missing; run docyard lock")
	if _, err := os.Stat(path); err == nil {
		t.Error("it wrote docyard.lock")
	}

	writeFile(t, path, "{\n  \"lockVersion\": 1,\n  \"sources\": {}\n}\n")
	_, err = FamilyView(load(), o)
	wantError(t, err, "docyard.lock: family is out of date (missing); run docyard lock")

	writeFile(t, path, "not a lock\n")
	_, err = FamilyView(load(), o)
	if err == nil || !strings.HasPrefix(err.Error(), "docyard.lock cannot be read: ") {
		t.Errorf("got error %v, want one saying docyard.lock cannot be read", err)
	}
	noCalls(t, log)
}

// The view reads only the family root's tree, so --source design= has
// nothing to replace, and neither has --source family= without a root.
func TestFamilyViewRefusesSourcesItDoesNotRead(t *testing.T) {
	r := rootRepo(t, "1.1.0")
	load, path := memberProject(t, r.Src())
	cache := lockMember(t, load, path)
	dir := t.TempDir()
	o, _ := options(path, Write, "1.1.0")
	o.SourceDir = cache
	o.Sources = map[string]string{"design": dir}
	_, err := FamilyView(load(), o)
	wantError(t, err, "--source design: design preview shows the design it is given, not site.design, so there is no tree to replace")

	root := t.TempDir()
	toml := filepath.Join(root, config.Filenames[0])
	writeFile(t, toml, "[site]\ntitle = \"P8N\"\nurl = \"https://tue-p8n.github.io\"\n\n[family]\n"+rootTable)
	p, err := config.Resolve(config.Source{ConfigPath: toml, Dir: root})
	if err != nil {
		t.Fatal(err)
	}
	o.Sources = map[string]string{"family": dir}
	_, err = FamilyView(p, o)
	wantError(t, err, "--source family: the site names no family.root, so there is no tree to replace")

	wantError(t, RefuseViewSources(nil, o), "--source family: no docyard.toml was found, so there is no tree to replace")
}
