// Package license knows the licenses the docyard.toml [legal] table can name:
// their display names, their canonical texts, and how to read the license
// expressions a project writes, such as "MIT OR Apache-2.0".
package license

import (
	"fmt"
	"sort"
	"strings"
)

// Info describes one known license.
type Info struct {
	// ID is the SPDX identifier.
	ID string
	// Name is the display name shown to readers.
	Name string
	// URL is the canonical text of the license.
	URL string
	// Documentation is true for licenses written for prose rather than code.
	Documentation bool
	// Files are the file names a project commonly gives this license's text.
	Files []string
}

var known = []Info{
	{ID: "MIT", Name: "MIT License", URL: "https://opensource.org/license/mit", Files: []string{"LICENSE-MIT", "LICENSE.MIT", "LICENSE_MIT"}},
	{ID: "Apache-2.0", Name: "Apache License 2.0", URL: "https://www.apache.org/licenses/LICENSE-2.0", Files: []string{"LICENSE-APACHE", "LICENSE-APACHE-2.0", "LICENSE.APACHE"}},
	{ID: "BSD-3-Clause", Name: "BSD 3-Clause License", URL: "https://opensource.org/license/bsd-3-clause", Files: []string{"LICENSE-BSD"}},
	{ID: "ISC", Name: "ISC License", URL: "https://opensource.org/license/isc-license-txt", Files: []string{"LICENSE-ISC"}},
	{ID: "MPL-2.0", Name: "Mozilla Public License 2.0", URL: "https://mozilla.org/MPL/2.0/", Files: []string{"LICENSE-MPL"}},
	{ID: "GPL-3.0-only", Name: "GNU General Public License v3.0 only", URL: "https://www.gnu.org/licenses/gpl-3.0.html", Files: []string{"LICENSE-GPL"}},
	{ID: "GPL-3.0-or-later", Name: "GNU General Public License v3.0 or later", URL: "https://www.gnu.org/licenses/gpl-3.0.html", Files: []string{"LICENSE-GPL"}},
	{ID: "LGPL-3.0-only", Name: "GNU Lesser General Public License v3.0 only", URL: "https://www.gnu.org/licenses/lgpl-3.0.html", Files: []string{"LICENSE-LGPL"}},
	{ID: "AGPL-3.0-only", Name: "GNU Affero General Public License v3.0 only", URL: "https://www.gnu.org/licenses/agpl-3.0.html", Files: []string{"LICENSE-AGPL"}},
	{ID: "CC-BY-4.0", Name: "Creative Commons Attribution 4.0", URL: "https://creativecommons.org/licenses/by/4.0/", Documentation: true},
	{ID: "CC-BY-SA-4.0", Name: "Creative Commons Attribution-ShareAlike 4.0", URL: "https://creativecommons.org/licenses/by-sa/4.0/", Documentation: true},
	{ID: "CC0-1.0", Name: "Creative Commons Zero v1.0 Universal", URL: "https://creativecommons.org/publicdomain/zero/1.0/", Documentation: true},
}

// Lookup returns the license with the identifier id.
func Lookup(id string) (Info, bool) {
	for _, info := range known {
		if info.ID == id {
			return info, true
		}
	}
	return Info{}, false
}

// IDs lists every identifier a configuration may name, sorted.
func IDs() []string {
	ids := make([]string, 0, len(known))
	for _, info := range known {
		ids = append(ids, info.ID)
	}
	sort.Strings(ids)
	return ids
}

// ParseExpression reads a license expression: one identifier, or several
// joined by OR, or several joined by AND. Parentheses and mixed operators are
// refused, so every expression means one thing. The empty string is no
// expression.
func ParseExpression(s string) (ids []string, op string, err error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, "", nil
	}
	if strings.ContainsAny(s, "()") {
		return nil, "", fmt.Errorf("%q: parentheses are not supported; write one operator, such as MIT OR Apache-2.0", s)
	}
	fields := strings.Fields(s)
	if strings.Join(fields, " ") != s {
		return nil, "", fmt.Errorf("%q: separate the licenses and operators with single spaces", s)
	}
	if len(fields)%2 == 0 {
		return nil, "", fmt.Errorf("%q: expected a license, then OR or AND, then another license", s)
	}
	for i := 1; i < len(fields); i += 2 {
		switch fields[i] {
		case "OR", "AND":
			if op == "" {
				op = fields[i]
			} else if op != fields[i] {
				return nil, "", fmt.Errorf("%q: use one operator, either OR or AND, not both", s)
			}
		default:
			return nil, "", fmt.Errorf("%q: %q must be OR or AND", s, fields[i])
		}
	}
	for i := 0; i < len(fields); i += 2 {
		if _, ok := Lookup(fields[i]); !ok {
			return nil, "", fmt.Errorf("%q: %q is not a known license (known: %s)", s, fields[i], strings.Join(IDs(), ", "))
		}
		for _, seen := range ids {
			if seen == fields[i] {
				return nil, "", fmt.Errorf("%q: %s is named twice", s, fields[i])
			}
		}
		ids = append(ids, fields[i])
	}
	return ids, op, nil
}

// Recognizable reports whether Detect can name the license id.
func Recognizable(id string) bool {
	return id == "MIT" || id == "Apache-2.0"
}

// Detect names the license of a license text by wording only that license
// has, or returns "" for a text it does not recognize. It errs toward "": a
// text that merely mentions a license, or a license that shares some of its
// wording (MIT-0 and the Boost license open like MIT), is not recognized.
func Detect(text string) string {
	switch {
	case strings.Contains(text, "Permission is hereby granted, free of charge") &&
		strings.Contains(text, "The above copyright notice and this permission notice shall be included"):
		return "MIT"
	case strings.HasPrefix(strings.TrimSpace(text), "Apache License") &&
		strings.Contains(text, "Version 2.0") &&
		strings.Contains(text, "TERMS AND CONDITIONS FOR USE, REPRODUCTION, AND DISTRIBUTION"):
		return "Apache-2.0"
	}
	return ""
}
