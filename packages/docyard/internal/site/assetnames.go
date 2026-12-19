package site

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/fsutil"
)

// NameError is the error for a file or folder that the site serves as it is,
// at p, its slash-separated path in the project, when its name holds a "%";
// key is the setting that names the folder holding it. It is nil for any
// other name.
//
// Hosts disagree on the address of such a name: a static host serves
// "a%20b.md" at "/a%2520b.md", while Nitro's server and Cloudflare Pages read
// the name as escaped and serve it at "/a%20b.md", the address of "a b.md".
// A "%" without two hex digits after it fails Nitro's build.
func NameError(key, p string, isDir bool) error {
	if !strings.Contains(path.Base(p), "%") {
		return nil
	}
	what := "file"
	if isDir {
		what = "folder"
	}
	return fmt.Errorf(`%s: the %s %s has "%%" in its name, which addresses read as the start of a percent escape; rename it without "%%"`, key, what, p)
}

// CheckNames reports each file and folder below dir whose name holds a "%"
// (see NameError). rel is dir's path in the project, which the messages use.
// A folder is named once, not each file in it. When the walk fails, its error
// comes with the names found before it.
func CheckNames(key, dir, rel string) error {
	var problems []error
	err := fsutil.Walk(dir, func(sub string, info fs.FileInfo) error {
		if sub == "" {
			return nil
		}
		p := filepath.ToSlash(filepath.Join(rel, sub))
		if err := NameError(key, p, info.IsDir()); err != nil {
			problems = append(problems, err)
		}
		return nil
	})
	if err != nil {
		problems = append(problems, fmt.Errorf("%s: %w", key, err))
	}
	return errors.Join(problems...)
}
