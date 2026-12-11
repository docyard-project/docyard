// Package legal writes the pages a site needs by default: the license page,
// with a card per license, and an optional cookie policy that states what the
// built site stores in the reader's browser, which other services the
// reader's browser contacts, and what servers may record. The pages are
// written to a directory of generated content, never into the project's own
// content, and a page the project already has at the same path is left alone.
package legal

import (
	"encoding/base64"
	"fmt"
	"io/fs"
	"net/mail"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/license"
)

// Options select the pages to write.
type Options struct {
	// LicensePage writes the license page.
	LicensePage bool
	// SoftwareLicense is the declared license expression of the software; empty
	// reads the license files at the project root instead.
	SoftwareLicense string
	// DocumentationLicense is the license of the documentation text; empty
	// leaves its section out.
	DocumentationLicense string
	// Files gives the file of each software license by identifier, relative to
	// the project root; an identifier not given is looked for by its usual names.
	Files map[string]string
	// Repo is the repository URL the license files are linked from; empty
	// links nothing.
	Repo string
	// SiteTitle names the software on the license page.
	SiteTitle string
	// CookiePolicy writes the cookie policy.
	CookiePolicy bool
	// Contact is how readers reach the operator about the policy: an email
	// address, an https URL, or a line of text.
	Contact string
	// Input describes the site the cookie policy is written for.
	Input CookieInput
}

// License is one license file of the project.
type License struct {
	Name string
	Text string
}

// conventional are the license files looked for at the top of the project, in
// this order. Files named LICENSE-* follow.
var conventional = []string{"LICENSE", "LICENSE.md", "LICENSE.txt", "COPYING"}

// readProjectFile reads a regular file inside root. A symbolic link is
// followed only while it stays inside root, so a link cannot publish a file
// from elsewhere on the machine.
func readProjectFile(root, rel string) (string, error) {
	path := filepath.Join(root, filepath.FromSlash(rel))
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	inside, err := filepath.Rel(realRoot, real)
	if err != nil || inside == ".." || strings.HasPrefix(inside, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%s points outside the project", rel)
	}
	info, err := os.Stat(real)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%s is not a regular file", rel)
	}
	data, err := os.ReadFile(real)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// exists reports whether root holds a file named name.
func exists(root, name string) bool {
	_, err := os.Lstat(filepath.Join(root, name))
	return err == nil
}

// Licenses reads the license files at the top of root: the conventional
// names, then every LICENSE-* file in name order.
func Licenses(root string) ([]License, error) {
	var names []string
	seen := map[string]bool{}
	for _, name := range conventional {
		if exists(root, name) {
			names = append(names, name)
			seen[name] = true
		}
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var extra []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasPrefix(e.Name(), "LICENSE-") && !seen[e.Name()] {
			extra = append(extra, e.Name())
		}
	}
	sort.Strings(extra)
	names = append(names, extra...)

	var out []License
	for _, name := range names {
		text, err := readProjectFile(root, name)
		if err != nil {
			return nil, err
		}
		out = append(out, License{Name: name, Text: text})
	}
	return out, nil
}

// Card is one license on the license page.
type Card struct {
	// Title is the display name of the license.
	Title string
	// File is the name the license text is downloaded as. Empty when the card
	// has no text.
	File string
	// Text is the license text the card shows and downloads.
	Text string
	// Link is the canonical text of the license, for a card without a file.
	Link string
	// Repo is the link to the license file in the repository; empty when
	// there is none to link.
	Repo string
}

// Page is the content of the license page.
type Page struct {
	// SiteTitle names the software the software section is about.
	SiteTitle string
	// Operator is how the software licenses combine: "OR", "AND", or "" for
	// one license.
	Operator string
	// Software are the cards of the software section; empty leaves the
	// section out.
	Software []Card
	// Documentation are the cards of the documentation section; empty leaves
	// the section out.
	Documentation []Card
}

// LicensePage renders the license page as Markdown. Each license is a card,
// the cards of a section sit in a grid, and each card carries its text, so the
// page needs no files of its own.
func LicensePage(p Page) string {
	var b strings.Builder
	b.WriteString("---\ntitle: License\ndescription: The software license and the documentation license of this site.\n---\n\n")

	if len(p.Software) > 0 {
		title := escapeText(strings.TrimSpace(p.SiteTitle))
		if title == "" {
			title = "This software"
		}
		b.WriteString("## Software\n\n")
		switch {
		case p.Operator == "OR":
			fmt.Fprintf(&b, "%s is available under either of the licenses below.\n\n", title)
		case p.Operator == "AND":
			fmt.Fprintf(&b, "%s is available under all of the licenses below.\n\n", title)
		case len(p.Software) == 1:
			fmt.Fprintf(&b, "%s is available under the license below.\n\n", title)
		default:
			fmt.Fprintf(&b, "%s is available under the licenses below.\n\n", title)
		}
		writeGrid(&b, p.Software)
	}

	if len(p.Documentation) > 0 {
		b.WriteString("## Documentation\n\n")
		if len(p.Documentation) == 1 {
			b.WriteString("The documentation of this site is available under the license below.\n\n")
		} else {
			b.WriteString("The documentation of this site is available under the licenses below.\n\n")
		}
		writeGrid(&b, p.Documentation)
	}
	return b.String()
}

// writeGrid writes the cards of a section in one grid.
func writeGrid(b *strings.Builder, cards []Card) {
	b.WriteString("::docyard-license-grid\n")
	for _, c := range cards {
		writeCard(b, c)
	}
	b.WriteString("::\n\n")
}

func writeCard(b *strings.Builder, c Card) {
	attrs := []string{attr("title", c.Title)}
	if c.Text != "" {
		attrs = append(attrs, attr("file", c.File), attr("text", base64.StdEncoding.EncodeToString([]byte(c.Text))))
	}
	if c.Link != "" {
		attrs = append(attrs, attr("link", c.Link))
	}
	if c.Repo != "" {
		attrs = append(attrs, attr("repo", c.Repo))
	}
	fmt.Fprintf(b, "::docyard-license-card{%s}\n::\n", strings.Join(attrs, " "))
}

// attr writes a component attribute. The value cannot contain a double quote,
// which would end it, so quotes become single quotes.
func attr(name, value string) string {
	return name + `="` + strings.ReplaceAll(value, `"`, "'") + `"`
}

var markdownSpecial = strings.NewReplacer(`\`, `\\`, "*", `\*`, "_", `\_`, "`", "\\`", "[", `\[`, "]", `\]`, "<", `\<`, ">", `\>`, "|", `\|`, "#", `\#`)

// escapeText keeps configured text literal in Markdown.
func escapeText(s string) string {
	s = markdownSpecial.Replace(s)
	if strings.HasPrefix(s, "- ") || strings.HasPrefix(s, "+ ") {
		s = `\` + s
	}
	return s
}

// repoFileURL links a file of a repository on a host whose file view is
// known: GitHub, GitLab (gitlab.com and hosts named gitlab.*), and Codeberg.
// Other hosts and an empty repository give "".
func repoFileURL(repo, file string) string {
	u, err := url.Parse(strings.TrimSpace(repo))
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return ""
	}
	project := strings.TrimSuffix(strings.Trim(u.Path, "/"), ".git")
	if !strings.Contains(project, "/") {
		return ""
	}
	var segments []string
	for _, s := range strings.Split(file, "/") {
		segments = append(segments, url.PathEscape(s))
	}
	base := "https://" + u.Host + "/" + project
	escaped := strings.Join(segments, "/")
	host := strings.TrimPrefix(u.Hostname(), "www.")
	switch {
	case host == "github.com":
		return base + "/blob/HEAD/" + escaped
	case host == "gitlab.com" || strings.HasPrefix(host, "gitlab."):
		return base + "/-/blob/HEAD/" + escaped
	case host == "codeberg.org":
		return base + "/src/branch/HEAD/" + escaped
	}
	return ""
}

// softwareCards builds the cards of the software section: the licenses the
// project declares, each with the file that holds its text, or else one card
// per license file at the project root that is a recognized license or has a
// conventional name.
func softwareCards(root string, opts Options) ([]Card, string, []string, error) {
	var warnings []string
	if opts.SoftwareLicense == "" {
		files, err := Licenses(root)
		if err != nil {
			return nil, "", nil, err
		}
		var cards []Card
		for _, f := range files {
			id := license.Detect(f.Text)
			isConventional := !strings.HasPrefix(f.Name, "LICENSE-")
			if id == "" && !isConventional {
				// LICENSE-THIRD-PARTY and similar files are not the project's license.
				continue
			}
			card := Card{Title: firstLine(f.Text, f.Name), File: f.Name, Text: f.Text, Repo: repoFileURL(opts.Repo, f.Name)}
			if info, ok := license.Lookup(id); ok {
				card.Title = info.Name
			}
			cards = append(cards, card)
		}
		if len(cards) == 0 {
			warnings = append(warnings, "no software license: the project has no license file at its root, and [legal.license] declares none")
		}
		return cards, "", warnings, nil
	}

	ids, op, err := license.ParseExpression(opts.SoftwareLicense)
	if err != nil {
		return nil, "", nil, err
	}
	var cards []Card
	for _, id := range ids {
		info, _ := license.Lookup(id)
		card := Card{Title: info.Name, Link: info.URL}
		if rel, given := opts.Files[id]; given {
			// A file the configuration names must exist; nothing is guessed.
			text, err := readProjectFile(root, rel)
			if err != nil {
				return nil, "", nil, fmt.Errorf("legal.license.files.%s: %w", id, err)
			}
			card.File, card.Text, card.Repo = filepath.Base(filepath.FromSlash(rel)), text, repoFileURL(opts.Repo, rel)
		} else if name, text, other, err := findLicenseFile(root, info, len(ids) == 1); err != nil {
			return nil, "", nil, err
		} else if name != "" {
			card.File, card.Text, card.Repo = name, text, repoFileURL(opts.Repo, name)
		} else if other != "" {
			warnings = append(warnings, fmt.Sprintf("software license %s: %s does not hold that license; name its file in [legal.license.files]", id, other))
		} else {
			warnings = append(warnings, fmt.Sprintf("software license %s: no license file at the project root (looked for %s; name one in [legal.license.files])",
				id, strings.Join(candidateNames(info, len(ids) == 1), ", ")))
		}
		cards = append(cards, card)
	}
	return cards, op, warnings, nil
}

// candidateNames are the file names a license's text may have, in order of
// preference. A single license may also be the project's conventional LICENSE.
func candidateNames(info license.Info, single bool) []string {
	names := append([]string{}, info.Files...)
	if single {
		names = append(names, conventional...)
	}
	return names
}

// findLicenseFile finds the file of a declared license and reads it. A file
// named for the license is taken as it is. A conventional file such as LICENSE
// must hold that license when Detect can recognize it. When it holds another
// one, its name is returned as other, so the caller can say which file it was.
func findLicenseFile(root string, info license.Info, single bool) (name, text, other string, err error) {
	named := len(info.Files)
	for i, candidate := range candidateNames(info, single) {
		if !exists(root, candidate) {
			continue
		}
		text, err := readProjectFile(root, candidate)
		if err != nil {
			return "", "", "", err
		}
		if i < named {
			return candidate, text, "", nil
		}
		if d := license.Detect(text); d == info.ID || (d == "" && !license.Recognizable(info.ID)) {
			return candidate, text, "", nil
		}
		if other == "" {
			other = candidate
		}
	}
	return "", "", other, nil
}

// firstLine is the first line of a license text when it is short enough to be
// a title, and the file name otherwise.
func firstLine(text, name string) string {
	line := strings.TrimSpace(strings.SplitN(strings.TrimSpace(text), "\n", 2)[0])
	if line == "" || len(line) > 80 {
		return name
	}
	return line
}

// CookieInput is what the cookie policy is written from. It is derived from
// the configuration and the environment of the build.
type CookieInput struct {
	RenderMode    string // render.mode: "static", "hybrid", or "ssr"
	RenderTarget  string // render.target
	SearchBackend string // search.backend: "content", "pagefind", or "algolia"
	// FontsHost is the host the theme loads its typefaces from on every page
	// view; empty when the site serves them itself.
	FontsHost string
}

// Review lists what the operator should check before publishing the policy:
// what the site does that some readings of EU law treat as needing the
// reader's consent. The readings are not settled, so each point says what
// happens and why it may matter, and none is presented as a rule.
func Review(in CookieInput) []string {
	var points []string
	if in.FontsHost != "" {
		points = append(points, fmt.Sprintf("the typefaces load from %s on every page view, which sends the reader's IP address there. "+
			"Some EU courts and regulators have held that this needs the reader's consent (for example the Munich Regional Court in 2022), "+
			"and the site does not ask for it; serving the typefaces from the site avoids the question", in.FontsHost))
	}
	if in.SearchBackend == "content" || in.SearchBackend == "" {
		points = append(points, "the built-in search keeps a copy of the search index in the reader's local storage on the first visit. "+
			"It holds only the site's content, but whether storing it counts as strictly necessary under the ePrivacy rules is a judgment to make")
	}
	return points
}

// CookiePage renders the cookie policy for the site described by in. It
// states facts only; the judgments the operator makes are in Review.
func CookiePage(in CookieInput, contact string) string {
	var b strings.Builder
	b.WriteString("---\ntitle: Cookie policy\ndescription: What this site stores in your browser, which other services your browser contacts, and what servers may record.\n---\n\n")

	b.WriteString("## Cookies\n\nThis site sets no cookies.\n\n")

	b.WriteString("## Browser storage\n\n")
	b.WriteString("The site keeps the following in your browser's local storage.\n")
	b.WriteString("You can clear it at any time in your browser's settings.\n\n")
	b.WriteString("| Name | What it holds | When it is stored |\n| --- | --- | --- |\n")
	b.WriteString("| `nuxt-color-mode` | The color mode, light or dark. | When you choose a color mode, or when the site sets one. |\n")
	b.WriteString("| `docyard-reader-color-mode` | Your own color mode, kept while the site sets one. | When the site sets a color mode. |\n")
	switch in.SearchBackend {
	case "", "content":
		b.WriteString("| Names starting with `content_` | A copy of the site's search index. It holds the site's content and nothing about you. | On your first visit, so that search works without downloading the index again. |\n")
	case "algolia":
		b.WriteString("| Names starting with `__DOCSEARCH_RECENT_SEARCHES__` and `__DOCSEARCH_FAVORITE_SEARCHES__` | Your recent and saved searches. | When you search. |\n")
	}

	b.WriteString("\n## Other services\n\n")
	b.WriteString("While you read, your browser contacts the following services.\n")
	b.WriteString("Each receives your IP address and the details your browser sends with every request.\n\n")
	if in.FontsHost == "fonts.googleapis.com" {
		b.WriteString("- **Google Fonts** (`fonts.googleapis.com` and `fonts.gstatic.com`) provides the typefaces, on every page view.\n")
	} else if in.FontsHost != "" {
		fmt.Fprintf(&b, "- **The typeface service** at `%s` provides the typefaces, on every page view.\n", in.FontsHost)
	}
	b.WriteString("- **Iconify** (`api.iconify.design`) may provide an icon that the site does not include itself.\n")
	if in.SearchBackend == "algolia" {
		b.WriteString("- **Algolia** receives your search queries, when you search, and runs the search.\n")
	}

	b.WriteString("\n## Servers and logs\n\n")
	if in.RenderMode == "" || in.RenderMode == "static" {
		b.WriteString("The hosting provider may record each request, including your IP address and the page you request.\n")
	} else {
		b.WriteString("The server that runs this site, and its hosting provider, may record each request, including your IP address and the page you request.\n")
	}

	b.WriteString("\n## Contact\n\n")
	fmt.Fprintf(&b, "Questions about this policy: %s.\n", contactText(contact))
	return b.String()
}

// contactText writes the contact as a link when it is an email address or an
// https URL, and as plain text otherwise.
func contactText(contact string) string {
	contact = strings.TrimSpace(contact)
	if addr, err := mail.ParseAddress(contact); err == nil && addr.Address == contact {
		return fmt.Sprintf("[%s](mailto:%s)", escapeText(contact), contact)
	}
	if u, err := url.Parse(contact); err == nil && u.Scheme == "https" && u.Host != "" {
		return fmt.Sprintf("<%s>", contact)
	}
	return escapeText(contact)
}

var numericPrefix = regexp.MustCompile(`^\d+\.`)

var pageExtensions = map[string]bool{".md": true, ".qmd": true, ".ipynb": true, ".mdoc": true, ".markdoc": true}

// hasPage reports whether the project's content has a page at route (such as
// "legal/license"), whatever its extension and numeric ordering prefixes.
func hasPage(contentDir, route string) bool {
	found := false
	_ = filepath.WalkDir(contentDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || found {
			return nil
		}
		ext := filepath.Ext(path)
		if d.IsDir() || !pageExtensions[ext] {
			return nil
		}
		rel, err := filepath.Rel(contentDir, strings.TrimSuffix(path, ext))
		if err != nil {
			return nil
		}
		parts := strings.Split(filepath.ToSlash(rel), "/")
		for i, p := range parts {
			parts[i] = numericPrefix.ReplaceAllString(p, "")
		}
		if strings.Join(parts, "/") == route {
			found = true
		}
		return nil
	})
	return found
}

// Generate writes the generated pages into dir, under legal/, and returns the
// paths written and warnings to show the operator. contentDir is the project's
// content directory: a page already there at the same route is not written,
// so the project's own page always wins. root is the project root, where the
// license files are read from. Everything the previous run wrote to dir is
// removed first, so a page that is turned off disappears.
func Generate(root, contentDir string, opts Options, dir string) (written, warnings []string, err error) {
	if err := os.RemoveAll(dir); err != nil {
		return nil, nil, err
	}
	if !opts.LicensePage && !opts.CookiePolicy {
		return nil, nil, nil
	}
	out := filepath.Join(dir, "legal")
	if err := os.MkdirAll(out, 0o755); err != nil {
		return nil, nil, err
	}
	write := func(name, body string) error {
		path := filepath.Join(out, name)
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			return err
		}
		written = append(written, path)
		return nil
	}

	if opts.LicensePage && !hasPage(contentDir, "legal/license") {
		cards, op, licenseWarnings, err := softwareCards(root, opts)
		if err != nil {
			return nil, nil, err
		}
		warnings = append(warnings, licenseWarnings...)
		page := Page{SiteTitle: opts.SiteTitle, Operator: op, Software: cards}
		if opts.DocumentationLicense != "" {
			info, ok := license.Lookup(opts.DocumentationLicense)
			if !ok {
				return nil, nil, fmt.Errorf("documentation license %q is not a known license", opts.DocumentationLicense)
			}
			page.Documentation = []Card{{Title: info.Name, Link: info.URL}}
		}
		if len(page.Software) > 0 || len(page.Documentation) > 0 {
			if err := write("license.md", LicensePage(page)); err != nil {
				return nil, nil, err
			}
		}
	}

	if opts.CookiePolicy && !hasPage(contentDir, "legal/cookies") {
		if err := write("cookies.md", CookiePage(opts.Input, opts.Contact)); err != nil {
			return nil, nil, err
		}
		for _, point := range Review(opts.Input) {
			warnings = append(warnings, "cookie policy: "+point)
		}
		warnings = append(warnings, "cookie policy: review the generated page before publishing; it states what the build does and is not legal advice")
	}
	return written, warnings, nil
}
