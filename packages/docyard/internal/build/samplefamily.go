package build

import "github.com/docyard-project/docyard/packages/docyard/internal/config"

// SampleFamily is the family a specimen shows outside a family project: a
// bar and a menu of sites, so every design shows how it styles both. Its
// root is the specimen itself, at c.Site.URL (else "/"), and its members are
// the specimen's guide and API reference below it, so a hosted specimen
// links nowhere outside itself.
//
// It publishes nothing: a design preview writes no sites.json and never
// refreshes its bar. The specimen's docyard.toml has no [family]; the
// command sets the view, as it sets the design.
func SampleFamily(c *config.Config) *config.FamilyView {
	root := "/"
	if c.Site.URL != "" {
		root = c.Site.Origin() + c.Site.BasePath()
	}
	return &config.FamilyView{
		RootTitle: c.Site.Title,
		RootURL:   root,
		Switcher:  true,
		Bar:       &config.FamilyBar{Mark: "Docyard", Label: "sample family", Sites: true},
		Sites: []config.FamilySite{
			// The build writes these pages as guide.html and api.html, which
			// a static host serves at /guide and /api, and not always at
			// /guide/ and /api/.
			{Label: "Guide", URL: root + "guide", Description: "Pages written in Markdown", Icon: "i-lucide-book-open"},
			{Label: "API reference", URL: root + "api", Description: "Reference pages of the sample's code", Icon: "i-lucide-braces"},
		},
	}
}
