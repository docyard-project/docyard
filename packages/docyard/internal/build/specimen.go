package build

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/fsutil"
	"github.com/docyard-project/docyard/packages/docyard/internal/site"
)

// Specimen is a design shown on the design specimen, a project of its own
// with every page type and API files already extracted.
type Specimen struct {
	// Design is a DESIGN.md, a directory holding one, or a built-in preset.
	Design string
	// Dir is the directory the design belongs to; the command's files go in
	// its .docyard directory.
	Dir  string
	Port int // 0 uses the default
	// Host is the address the development server listens on, such as a
	// tailnet address; empty keeps Nuxt's default, this machine only.
	Host string
	// Check builds the site instead of serving it, and fails when a page is
	// missing from the result.
	Check bool
	// Output, with Check, is where the built site is copied to.
	Output string
	// Sample shows the design on the sample specimen, one page of every
	// element with a small site around it, instead of the full specimen.
	Sample bool
	// URL is the address the specimen is built for, such as
	// https://example.org/themes/chart/specimen/; its path is the base path.
	// Empty builds it for the root of a host.
	URL string
	// Family is the family whose bar and menu the specimen shows: that of
	// the project the command runs in. Nil shows SampleFamily.
	Family *config.FamilyView
}

// designFile names the design to show: the DESIGN.md that Design is or holds,
// or else the preset it names.
func designFile(dir, design string) (string, error) {
	if design == "" {
		design = "."
	}
	path := design
	if !filepath.IsAbs(path) {
		path = filepath.Join(dir, path)
	}
	info, err := os.Stat(path)
	switch {
	case err != nil:
		// Not a file: a preset name, which the site checks.
		if strings.ContainsAny(design, `/\`) || filepath.Ext(design) != "" {
			return "", fmt.Errorf("design %q: %w", design, err)
		}
		return design, nil
	case info.IsDir():
		path = filepath.Join(path, "DESIGN.md")
		if _, err := os.Stat(path); err != nil {
			return "", fmt.Errorf("design %q has no DESIGN.md; name a DESIGN.md, a preset, or a directory holding one", design)
		}
	}
	return path, nil
}

// PreviewDesign shows a design on the specimen: it serves the specimen, which
// restarts when the design's files change, or with s.Check builds it and
// checks that every page came out.
func PreviewDesign(s Specimen, o Options) error {
	design, err := designFile(s.Dir, s.Design)
	if err != nil {
		return err
	}
	if err := config.IgnoreWorkspace(s.Dir); err != nil {
		return err
	}
	// The directories sit directly in .docyard, as a project's workspace does;
	// both specimens share the application and its dependencies.
	// One level deeper, Tailwind found only a tenth of the theme's responsive
	// classes and the specimen rendered without its layout.
	work := filepath.Join(s.Dir, config.WorkspaceDir)
	kind, root := site.FullSpecimen, filepath.Join(work, "design-specimen")
	if s.Sample {
		kind, root = site.SampleSpecimen, filepath.Join(work, "design-sample")
	}
	if err := site.UnpackSpecimen(kind, root); err != nil {
		return err
	}
	p, err := config.Resolve(config.Source{ConfigPath: filepath.Join(root, config.Filenames[0]), Dir: root})
	if err != nil {
		return err
	}
	if err := s.configure(p, design); err != nil {
		return err
	}
	o.Workspace = filepath.Join(work, "design-site")
	o.APIDir = filepath.Join(root, "api")

	if !s.Check {
		return Dev(p, o, s.devArgs())
	}
	if err := Build(p, o); err != nil {
		return err
	}
	built := filepath.Join(root, p.Config.Site.Output)
	if err := checkRoutes(kind, built, p.Family); err != nil {
		return err
	}
	if s.Output != "" {
		if err := os.RemoveAll(s.Output); err != nil {
			return err
		}
		if err := fsutil.CopyTree(built, s.Output); err != nil {
			return err
		}
		built = s.Output
	}
	if o.Stderr != nil {
		fmt.Fprintf(o.Stderr, "docyard: the %s built with every page, in %s\n", kind, built)
	}
	return nil
}

// configure applies the design and the command's options to the specimen's
// project, which is built as a preview: unlisted and without a sitemap.
// The specimen shows s.Family, the family of the project the command runs
// in, or else the sample family at the specimen's own address.
func (s Specimen) configure(p *config.Project, design string) error {
	p.Preview = true
	if s.URL != "" {
		u, err := url.Parse(s.URL)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery {
			return fmt.Errorf("--url %q: give the address the site is served at, such as https://example.org/themes/chart/specimen/", s.URL)
		}
		p.Config.Site.URL = s.URL
	}
	p.Family = s.Family
	if p.Family == nil {
		p.Family = SampleFamily(p.Config)
	}
	p.Config.Site.Design = design
	p.Config.Site.Output = "dist"
	if s.Port != 0 {
		p.Config.Dev.Port = s.Port
	}
	return nil
}

// checkRoutes fails when a page of the specimen is missing from the built
// site, or its home page has no element with the class of the bar or of
// the menu button of family, the family it shows, when it has one. A design
// that hides an element with CSS still passes. Nuxt leaves out a page that
// fails to render and still exits with status 0, which would let a broken
// design pass.
func checkRoutes(kind site.SpecimenKind, dir string, family *config.FamilyView) error {
	routes, err := site.SpecimenRoutes(kind)
	if err != nil {
		return err
	}
	var missing []string
	for _, route := range routes {
		if _, err := os.Stat(filepath.Join(dir, routeFile(route))); err != nil {
			missing = append(missing, route)
		}
	}
	if len(missing) > 0 {
		return errors.New("the design left these specimen pages out of the build: " + strings.Join(missing, ", "))
	}
	if family == nil {
		return nil
	}
	home, err := os.ReadFile(filepath.Join(dir, routeFile("/")))
	if err != nil {
		return err
	}
	classes := classNames(string(home))
	switch {
	case family.Bar != nil && !classes["dy-network"]:
		return fmt.Errorf("the %s's home page has no element with the class dy-network, the family bar", kind)
	case family.Switcher && !classes["dy-switcher"]:
		return fmt.Errorf("the %s's home page has no element with the class dy-switcher, the site menu button", kind)
	}
	return nil
}

// classAttribute is an element's class attribute as the prerenderer writes it.
var classAttribute = regexp.MustCompile(`\sclass="([^"]*)"`)

// classNames are the class names of the elements of a page, so a name that
// only a style sheet holds does not count.
func classNames(page string) map[string]bool {
	names := map[string]bool{}
	for _, m := range classAttribute.FindAllStringSubmatch(page, -1) {
		for _, name := range strings.Fields(m[1]) {
			names[name] = true
		}
	}
	return names
}

// routeFile is the file a static build writes a route as: route.html, or
// the directory's index.html for a route ending in a slash (the home page,
// a page named index).
func routeFile(route string) string {
	if strings.HasSuffix(route, "/") {
		return filepath.FromSlash(strings.TrimPrefix(route, "/") + "index.html")
	}
	return filepath.FromSlash(strings.TrimPrefix(route, "/")) + ".html"
}

// devArgs are the flags passed on to Nuxt's development server.
func (s Specimen) devArgs() []string {
	if s.Host == "" {
		return nil
	}
	return []string{"--host", s.Host}
}
