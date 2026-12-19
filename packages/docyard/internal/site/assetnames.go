package site

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/fsutil"
)

// checkAssetNames reports each file and folder below dir, the project's
// site.assets, whose name holds a "%". The site serves these files as they
// are, and hosts disagree on the address of such a name: a static host
// serves "a%20b.md" at "/a%2520b.md", while Nitro's server and Cloudflare
// Pages read the name as escaped and serve it at "/a%20b.md", the address
// of "a b.md". A "%" without two hex digits after it fails Nitro's build.
// rel names dir in the messages, as the project spells it.
func checkAssetNames(dir, rel string) error {
	var problems []error
	err := fsutil.Walk(dir, func(path string, info fs.FileInfo) error {
		if path != "" && strings.Contains(info.Name(), "%") {
			what := "file"
			if info.IsDir() {
				what = "folder"
			}
			problems = append(problems, fmt.Errorf(
				"site.assets: the %s %s has %q in its name, which an address reads as a percent escape; rename it without the percent escape",
				what, filepath.ToSlash(filepath.Join(rel, path)), "%"))
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("site.assets: %w", err)
	}
	return errors.Join(problems...)
}
