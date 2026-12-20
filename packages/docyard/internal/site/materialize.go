package site

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/fsutil"
)

// marker identifies a directory Materialize created, and may therefore empty.
const marker = ".docyard-workspace"

// DefaultWorkspace is where a project's managed application is written.
func DefaultWorkspace(root string) string {
	return filepath.Join(root, config.WorkspaceDir, "site")
}

// Materialize writes the managed application for p into dir (or the default
// workspace) and returns that directory. Everything in it is rewritten, except
// the installed dependencies. It needs no network.
func Materialize(p *config.Project, dir string) (string, error) {
	// Checked before anything is written, so the error comes first.
	if assets := p.Config.Site.Assets; assets != "" {
		if err := CheckNames("site.assets", filepath.Join(p.Root, assets), assets); err != nil {
			return "", err
		}
	}
	if err := CheckFamilyFavicon(p); err != nil {
		return "", err
	}
	if err := checkFamilyFiles(p); err != nil {
		return "", err
	}
	managed := dir == ""
	if managed {
		dir = DefaultWorkspace(p.Root)
		if err := config.IgnoreWorkspace(p.Root); err != nil {
			return "", err
		}
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	if err := empty(dir, managed); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, marker), nil, 0o644); err != nil {
		return "", err
	}
	if err := unpack(dir); err != nil {
		return "", err
	}

	c := p.Config
	if err := fsutil.WriteFile(filepath.Join(dir, "app", "app.config.ts"), strings.NewReader(AppConfig(c, p.Family, p.Preview))); err != nil {
		return "", err
	}
	if err := appendSource(filepath.Join(dir, "app", "assets", "css", "site.css"), filepath.Join(p.Root, c.Site.Content)); err != nil {
		return "", err
	}
	if c.Site.Components != "" {
		// Components under components/content are global, so Markdown can use them.
		if err := fsutil.CopyTree(filepath.Join(p.Root, c.Site.Components), filepath.Join(dir, "app", "components", "content")); err != nil {
			return "", fmt.Errorf("site.components: %w", err)
		}
	}
	if c.Site.Assets != "" {
		if err := fsutil.CopyTree(filepath.Join(p.Root, c.Site.Assets), filepath.Join(dir, "public")); err != nil {
			return "", fmt.Errorf("site.assets: %w", err)
		}
	}
	// After site.assets, so the check above has seen what it would replace.
	if err := copyFamilyFavicon(p, dir); err != nil {
		return "", err
	}
	// A design preview publishes nothing of a family.
	if err := writeSitesJSON(p, dir); err != nil {
		return "", err
	}
	return dir, nil
}

// empty creates dir, or clears one this package created before, keeping
// node_modules. Any other non-empty directory is left alone and reported.
func empty(dir string, managed bool) error {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return os.MkdirAll(dir, 0o755)
	}
	if err != nil {
		return err
	}
	if len(entries) > 0 && !managed {
		if _, err := os.Stat(filepath.Join(dir, marker)); err != nil {
			return fmt.Errorf("%s is not empty and docyard did not create it; choose another directory", dir)
		}
	}
	for _, entry := range entries {
		if entry.Name() == "node_modules" {
			continue
		}
		if err := os.RemoveAll(filepath.Join(dir, entry.Name())); err != nil {
			return err
		}
	}
	return nil
}

// appendSource tells Tailwind to scan the content for utility classes used
// inside Markdown; the path has to be literal in the stylesheet.
func appendSource(css, content string) error {
	f, err := os.OpenFile(css, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(f, "@source \"%s\";\n", filepath.ToSlash(content))
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	return err
}
