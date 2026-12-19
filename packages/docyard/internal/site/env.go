package site

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/versions"
)

// Env is the environment the site application reads, for every command that
// runs it: the variables to add to the caller's, whose value getenv reports.
//
// A project with its own Nuxt application keeps its identity, content, base
// path and design there; only the settings that decide how it is built are
// passed on.
func Env(p *config.Project, workspace string, slots []versions.Slot, getenv func(string) string) (map[string]string, error) {
	c := p.Config
	managed := c.Site.NuxtProject == ""

	env := map[string]string{
		"DOCYARD_SEARCH_BACKEND":     c.Search.Backend,
		"DOCYARD_RENDER_MODE":        c.Render.Mode,
		"DOCYARD_RENDER_TARGET":      c.Render.Target,
		"DOCYARD_CONTENT_RUNTIME":    c.Render.ContentRuntime,
		"DOCYARD_D1_BINDING":         "DB",
		"DOCYARD_RENDER_PRERENDER":   jsonValue(append([]string{}, c.Render.Prerender...)),
		"DOCYARD_RENDER_ROUTE_RULES": jsonValue(orEmpty(c.Render.RouteRules)),
		// The command line extracts the APIs itself.
		"DOCYARD_SKIP":            "1",
		"NUXT_TELEMETRY_DISABLED": "1",
	}
	names, err := fileNames(getenv)
	if err != nil {
		return nil, err
	}
	env["DOCYARD_FILE_NAMES"] = names
	// Nuxt's build peaks well above Node's default heap on a site of any size.
	if getenv("NODE_OPTIONS") == "" {
		env["NODE_OPTIONS"] = "--max-old-space-size=8192"
	}
	if c.Render.OGImages {
		env["DOCYARD_OG_IMAGES"] = "1"
	}
	if c.Site.URL != "" {
		env["NUXT_PUBLIC_SITE_URL"] = c.Site.Origin()
		env["NUXT_APP_BASE_URL"] = c.Site.BasePath()
	}
	switch {
	// A design preview is a sample of a design, not a site of its own.
	case p.Preview:
		env["DOCYARD_UNLISTED"] = "1"
	// The sitemap lists absolute addresses, so it needs the site URL.
	case c.Site.WantsSitemap() && c.Site.URL != "":
		env["DOCYARD_SITEMAP"] = "1"
		// A family root's index names its own sitemap and its members'.
		if PublishesSitemapIndex(p) {
			env["DOCYARD_SITEMAP_INDEX"] = jsonValue(SitemapIndex(p.Family))
		}
	}
	// The theme reads a missing variable as on; a preview keeps these values,
	// and DOCYARD_UNLISTED is what turns its Markdown pages and LLM files off.
	env["DOCYARD_MARKDOWN_PAGES"] = flag(c.Site.WantsMarkdownPages())
	env["DOCYARD_LLMS"] = flag(c.Site.WantsLLMs())
	// A family root's llms.txt links its members' (a preview has none).
	if publishesFamily(p) && c.Site.WantsLLMs() {
		if links := FamilyLLMs(p.Family); len(links) > 0 {
			env["DOCYARD_FAMILY_LLMS"] = jsonValue(links)
		}
	}
	env["DOCYARD_PAGE_ACTIONS"] = flag(c.Site.ShowsPageActions())
	if len(slots) > 0 {
		env["DOCYARD_VERSIONS"] = jsonValue(slots)
	}
	// Pages the command generates (see the legal package) are a content source
	// of their own, so the project's content is never written to.
	env["DOCYARD_GENERATED_DIR"] = GeneratedContentDir(p.Root)

	if managed {
		env["DOCYARD_THEME_PATH"] = filepath.Join(workspace, "theme")
		env["DOCYARD_CONTENT_DIR"] = filepath.Join(p.Root, c.Site.Content)
		env["DOCYARD_SITE_TITLE"] = c.Site.Title
		env["DOCYARD_SITE_DESCRIPTION"] = c.Site.Description
		env["DOCYARD_SITE_REPO"] = c.Site.Repo
		env["NUXT_APP_BASE_URL"] = c.Site.BasePath()
		if len(c.Site.CSS) > 0 {
			files := make([]string, len(c.Site.CSS))
			for i, file := range c.Site.CSS {
				files[i] = filepath.Join(p.Root, file)
			}
			env["DOCYARD_SITE_CSS"] = jsonValue(files)
		}
		if exclude := c.Site.ContentExclude(); len(exclude) > 0 {
			env["DOCYARD_CONTENT_EXCLUDE"] = jsonValue(exclude)
		}
	}
	if managed || c.Site.Design != "" {
		if err := designEnv(env, p); err != nil {
			return nil, err
		}
	}

	for k, v := range c.Env {
		env[k] = v
	}
	return env, nil
}

// goos is the platform the build runs on; tests set another.
var goos = runtime.GOOS

// fileNames tells the theme which file names the build can write:
// "windows" when it runs on Windows, whose file systems forbid characters
// such as ":" and "|" that an API item's name can hold, and "posix"
// otherwise. A DOCYARD_FILE_NAMES of the caller's chooses either on any
// platform, such as to build the site a Windows host serves.
func fileNames(getenv func(string) string) (string, error) {
	switch names := getenv("DOCYARD_FILE_NAMES"); names {
	case "posix", "windows":
		return names, nil
	case "":
	default:
		return "", fmt.Errorf("DOCYARD_FILE_NAMES: %q is neither \"posix\" nor \"windows\"", names)
	}
	if goos == "windows" {
		return "windows", nil
	}
	return "posix", nil
}

// flag encodes a setting as the theme reads it.
func flag(on bool) string {
	if on {
		return "1"
	}
	return "0"
}

// designEnv tells the theme which design to apply.
func designEnv(env map[string]string, p *config.Project) error {
	design := p.Config.Site.Design
	usePath := func(file string) {
		env["DOCYARD_THEME_MODE"] = "path"
		env["DOCYARD_THEME_PATH_OVERRIDE"] = file
	}
	if design == "none" {
		env["DOCYARD_THEME_MODE"] = "disabled"
		return nil
	}
	if design == "" {
		// The theme would look beside the application, not in the project.
		own := filepath.Join(p.Root, "DESIGN.md")
		if _, err := os.Stat(own); err == nil {
			usePath(own)
		} else {
			env["DOCYARD_THEME_MODE"] = "auto"
		}
		return nil
	}
	presets, err := Presets()
	if err != nil {
		return err
	}
	if slices.Contains(presets, design) {
		env["DOCYARD_THEME_MODE"] = "json"
		env["DOCYARD_THEME_JSON_OVERRIDE"] = jsonValue(map[string]string{"extends": design})
		return nil
	}
	file := design
	if !filepath.IsAbs(file) {
		file = filepath.Join(p.Root, design)
	}
	if info, err := os.Stat(file); err != nil || info.IsDir() {
		return fmt.Errorf("site.design: %q is neither a file, \"none\", nor a preset (%s)", design, strings.Join(presets, ", "))
	}
	usePath(file)
	return nil
}

func orEmpty(rules map[string]map[string]any) map[string]map[string]any {
	if rules == nil {
		return map[string]map[string]any{}
	}
	return rules
}

// jsonValue encodes values that cannot fail to marshal.
func jsonValue(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// GeneratedContentDir is the directory of the content pages the command
// generates. It sits in the project's workspace directory, which version
// control ignores.
func GeneratedContentDir(root string) string {
	return filepath.Join(root, config.WorkspaceDir, "generated", "content")
}
