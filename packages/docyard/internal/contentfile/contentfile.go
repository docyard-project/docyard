// Package contentfile says which files of a site's content are pages and
// which part of their names only orders them. The configuration, the legal
// pages, and the site's assets all read content files, and must agree.
package contentfile

import (
	"regexp"
	"sort"
)

// extensions are the files the theme's content collection reads as pages
// (the include glob of templates/site/content.config.ts).
var extensions = map[string]bool{".md": true, ".qmd": true, ".ipynb": true, ".mdoc": true, ".markdoc": true}

// IsPage reports whether a file with the extension ext, such as ".md", is a
// page.
func IsPage(ext string) bool { return extensions[ext] }

// Extensions lists the file extensions of pages, sorted.
func Extensions() []string {
	list := make([]string, 0, len(extensions))
	for ext := range extensions {
		list = append(list, ext)
	}
	sort.Strings(list)
	return list
}

// orderPrefix is the number that orders a file or folder in the navigation
// ("2.docs"), which is no part of its address.
var orderPrefix = regexp.MustCompile(`^\d+\.`)

// WithoutOrder drops the ordering number from the name of a file or folder:
// "2.docs" is "docs".
func WithoutOrder(name string) string {
	return orderPrefix.ReplaceAllString(name, "")
}
