package config

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The addresses of a static build include the page routes of the theme's
// app that it prerenders without a content file, such as the blog listing.
// The theme finds them from its router (pageRoutes in nitro/sitemap.ts); this
// finds them from the files in app/pages, as Nuxt names a route after its
// file, so a page added to the theme fails here until the command lists it.
func TestAddressesListTheThemesAppPages(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "docyard-theme", "app", "pages")
	var want []string
	err := filepath.WalkDir(dir, func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(file, ".vue") {
			return err
		}
		rel, _ := filepath.Rel(dir, strings.TrimSuffix(file, ".vue"))
		segments := strings.Split(filepath.ToSlash(rel), "/")
		// A file beside a folder of the same name would be a parent route,
		// whose children this does not follow.
		if _, err := os.Stat(strings.TrimSuffix(file, ".vue")); err == nil {
			t.Fatalf("%s is a parent route; extend this test to nested routes", file)
		}
		if segments[len(segments)-1] == "index" {
			segments = segments[:len(segments)-1]
		}
		dynamic := slices.IndexFunc(segments, func(s string) bool { return strings.Contains(s, "[") })
		switch {
		case dynamic < 0:
			want = append(want, path.Join("/", strings.Join(segments, "/")))
		// An optional parameter or a catch-all as the whole path stands for
		// its parent, the root, which Nuxt prerenders (see pageRoutes).
		case len(segments) == 1 && (strings.HasPrefix(segments[0], "[[") || strings.HasPrefix(segments[0], "[...")):
			want = append(want, "/")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(want) == 0 {
		t.Fatalf("no page routes in %s", dir)
	}
	slices.Sort(want)
	want = slices.Compact(want)

	cfg := defaults()
	p := &Project{Root: t.TempDir(), Config: &cfg}
	if err := os.Mkdir(filepath.Join(p.Root, cfg.Site.Content), 0o755); err != nil {
		t.Fatal(err)
	}
	set, known, err := p.addresses()
	if err != nil || !known {
		t.Fatalf("addresses: %v, %v", known, err)
	}
	// Without content files or generated pages, every page is the app's.
	var got []string
	for _, page := range set.pages {
		got = append(got, page.address)
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("the command lists the app pages %v; the theme's app/pages gives %v", got, want)
	}
}
