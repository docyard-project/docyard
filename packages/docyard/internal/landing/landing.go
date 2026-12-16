// Package landing checks the front matter of a site's landing page, the
// index page at the root of the content directory, before a build.
package landing

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// Variants are the layouts of the landing hero, as the theme accepts them.
var Variants = []string{"standard", "featured", "minimal", "search", "none"}

// pages are the names a landing page can have.
var pages = []string{"index.md", "index.qmd", "index.mdoc"}

// Check reports a landing page in the content directory whose hero.variant
// names no layout of the theme. The theme fails such a page while it renders,
// so the build would otherwise go on without the landing page.
func Check(contentDir string) error {
	var problems []error
	for _, name := range pages {
		path := filepath.Join(contentDir, name)
		body, err := os.ReadFile(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if err := checkHero(body); err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", path, err))
		}
	}
	return errors.Join(problems...)
}

func checkHero(body []byte) error {
	front, ok := frontMatter(body)
	if !ok {
		return nil
	}
	var page struct {
		Hero struct {
			Variant string `yaml:"variant"`
		} `yaml:"hero"`
	}
	if err := yaml.Unmarshal(front, &page); err != nil {
		return fmt.Errorf("front matter: %w", err)
	}
	variant := page.Hero.Variant
	switch {
	case variant == "" || slices.Contains(Variants, variant):
		return nil
	case variant == "centered":
		return errors.New(`hero.variant "centered" was removed; use "standard", which aligns the hero with the page content`)
	default:
		return fmt.Errorf("hero.variant %q is not a hero layout; use one of %s", variant, strings.Join(Variants, ", "))
	}
}

// frontMatter returns the YAML between a leading "---" line and the next one.
func frontMatter(body []byte) ([]byte, bool) {
	body = bytes.ReplaceAll(body, []byte("\r\n"), []byte("\n"))
	rest, ok := bytes.CutPrefix(body, []byte("---\n"))
	if !ok {
		return nil, false
	}
	front, _, ok := bytes.Cut(rest, []byte("\n---"))
	if !ok {
		return nil, false
	}
	return front, true
}
