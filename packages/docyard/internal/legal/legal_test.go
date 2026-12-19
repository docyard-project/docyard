package legal

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/docyard-project/docyard/packages/docyard/internal/contentfile"
)

func writeFile(t *testing.T, root, name, body string) {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLicensesFindsTheConventionalFilesInOrder(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "LICENSE-MIT", "mit text")
	writeFile(t, root, "LICENSE-APACHE", "apache text")
	writeFile(t, root, "LICENSE", "main text")
	writeFile(t, root, "README.md", "not a license")
	got, err := Licenses(root)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, l := range got {
		names = append(names, l.Name)
	}
	if want := "LICENSE LICENSE-APACHE LICENSE-MIT"; strings.Join(names, " ") != want {
		t.Errorf("names %v, want %s", names, want)
	}
}

func TestLicensesNoneWhenTheProjectHasNone(t *testing.T) {
	got, err := Licenses(t.TempDir())
	if err != nil || len(got) != 0 {
		t.Errorf("got %v, %v; want none", got, err)
	}
}

func TestLicensePageShowsACardPerLicenseWithItsDownload(t *testing.T) {
	page := LicensePage(Page{
		SiteTitle: "Docyard",
		Operator:  "OR",
		Software: []Card{
			{Title: "MIT License", File: "LICENSE-MIT", Text: "MIT text", Repo: "https://github.com/a/b/blob/HEAD/LICENSE-MIT"},
			{Title: "Apache License 2.0", File: "LICENSE-APACHE", Text: "Apache text"},
		},
	})
	if strings.Contains(page, "```") || strings.Contains(page, "MIT text") {
		t.Errorf("the license text is not shown inline:\n%s", page)
	}
	for _, want := range []string{
		`::docyard-license-card{title="MIT License" file="LICENSE-MIT" text="`,
		`repo="https://github.com/a/b/blob/HEAD/LICENSE-MIT"`,
		`title="Apache License 2.0" file="LICENSE-APACHE"`,
		"::docyard-license-grid",
		"Docyard is available under either of the licenses below.",
		"## Software",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q:\n%s", want, page)
		}
	}
	if strings.Count(page, "::docyard-license-card{") != 2 || strings.Count(page, "::docyard-license-grid") != 1 {
		t.Errorf("one card per license:\n%s", page)
	}
	if !strings.HasPrefix(page, "---\ntitle: License\n") {
		t.Errorf("front matter missing:\n%s", page)
	}
}

func TestDownloadHoldsTheLicenseTextExactly(t *testing.T) {
	text := "Line one.\n\"Quoted\" and `ticks` and *stars*.\n"
	page := LicensePage(Page{Software: []Card{{Title: "X", File: "LICENSE", Text: text}}})
	prefix := "text=\""
	i := strings.Index(page, prefix)
	if i < 0 {
		t.Fatalf("no download:\n%s", page)
	}
	rest := page[i+len(prefix):]
	encoded := rest[:strings.Index(rest, "\"")]
	got, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || string(got) != text {
		t.Errorf("download holds %q (%v), want %q", got, err, text)
	}
}

func TestLicensePageSectionsSeparateSoftwareFromDocumentation(t *testing.T) {
	page := LicensePage(Page{
		SiteTitle:     "Docyard",
		Software:      []Card{{Title: "MIT License", File: "LICENSE-MIT", Text: "t"}},
		Documentation: []Card{{Title: "Creative Commons Attribution 4.0", Link: "https://creativecommons.org/licenses/by/4.0/"}},
	})
	software := strings.Index(page, "## Software")
	documentation := strings.Index(page, "## Documentation")
	if software < 0 || documentation < software {
		t.Fatalf("Software must come first, then Documentation:\n%s", page)
	}
	docCard := page[documentation:]
	if strings.Contains(docCard, "text=") || !strings.Contains(docCard, `link="https://creativecommons.org/licenses/by/4.0/"`) {
		t.Errorf("a documentation license links its text and carries none:\n%s", docCard)
	}
	if strings.Contains(page[software:documentation], `link=`) {
		t.Errorf("the software card has a file, not a link:\n%s", page)
	}
}

func TestLicensePageHasNoDocumentationSectionWithoutOne(t *testing.T) {
	page := LicensePage(Page{Software: []Card{{Title: "MIT License", File: "LICENSE-MIT", Text: "t"}}})
	if strings.Contains(page, "## Documentation") {
		t.Errorf("no documentation section without a documentation license:\n%s", page)
	}
	if !strings.Contains(page, "the license below") {
		t.Errorf("a single license is named in the singular:\n%s", page)
	}
}

func TestRepoFileURLForKnownHostsOnly(t *testing.T) {
	cases := map[string]string{
		"https://github.com/docyard-project/docyard":     "https://github.com/docyard-project/docyard/blob/HEAD/LICENSE",
		"https://github.com/docyard-project/docyard/":    "https://github.com/docyard-project/docyard/blob/HEAD/LICENSE",
		"https://github.com/docyard-project/docyard.git": "https://github.com/docyard-project/docyard/blob/HEAD/LICENSE",
		"https://github.com/docyard-project/docyard?x=1": "https://github.com/docyard-project/docyard/blob/HEAD/LICENSE",
		"https://gitlab.com/group/project":               "https://gitlab.com/group/project/-/blob/HEAD/LICENSE",
		"https://gitlab.example.org/group/project":       "https://gitlab.example.org/group/project/-/blob/HEAD/LICENSE",
		"https://codeberg.org/owner/repo":                "https://codeberg.org/owner/repo/src/branch/HEAD/LICENSE",
		"https://git.example.org/owner/repo":             "",
		"https://github.com/onlyowner":                   "",
		"":                                               "",
		"git@github.com:docyard-project/docyard.git":     "",
	}
	for repo, want := range cases {
		if got := repoFileURL(repo, "LICENSE"); got != want {
			t.Errorf("repoFileURL(%q) = %q, want %q", repo, got, want)
		}
	}
	if got := repoFileURL("https://github.com/a/b", "legal/MIT #1.txt"); got != "https://github.com/a/b/blob/HEAD/legal/MIT%20%231.txt" {
		t.Errorf("the file path is escaped: %q", got)
	}
}

func TestSoftwareLicenseFromTheFilesWhenNoneIsDeclared(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "LICENSE-MIT", "MIT License\n\nPermission is hereby granted, free of charge, to any person\n"+
		"The above copyright notice and this permission notice shall be included in all copies")
	writeFile(t, root, "LICENSE-APACHE", "                                 Apache License\n                           Version 2.0, January 2004\n"+
		"   TERMS AND CONDITIONS FOR USE, REPRODUCTION, AND DISTRIBUTION")
	dir := filepath.Join(t.TempDir(), "generated")
	if _, _, err := Generate(root, t.TempDir(), Options{LicensePage: true, Repo: "https://github.com/a/b"}, dir); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(filepath.Join(dir, "legal", "license.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`title="MIT License" file="LICENSE-MIT"`, `title="Apache License 2.0" file="LICENSE-APACHE"`, `repo="https://github.com/a/b/blob/HEAD/LICENSE-APACHE"`} {
		if !strings.Contains(string(page), want) {
			t.Errorf("page lacks %q:\n%s", want, page)
		}
	}
}

func TestDeclaredSoftwareLicenseUsesItsFiles(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "LICENSE-MIT", "mit")
	writeFile(t, root, "LICENSE-APACHE", "apache")
	dir := filepath.Join(t.TempDir(), "generated")
	written, warnings, err := Generate(root, t.TempDir(), Options{LicensePage: true, SoftwareLicense: "MIT AND Apache-2.0"}, dir)
	if err != nil || len(written) != 1 || len(warnings) != 0 {
		t.Fatalf("written %v, warnings %v, err %v", written, warnings, err)
	}
	page, _ := os.ReadFile(filepath.Join(dir, "legal", "license.md"))
	if !strings.Contains(string(page), "under all of the licenses below") {
		t.Errorf("AND names every license:\n%s", page)
	}
}

func TestAGenericLicenseFileMustHoldTheDeclaredLicense(t *testing.T) {
	apache := "Apache License\nVersion 2.0, January 2004\n\nTERMS AND CONDITIONS FOR USE, REPRODUCTION, AND DISTRIBUTION\n"
	for _, tc := range []struct {
		name, declared, text string
		attached             bool
	}{
		{"the declared license", "Apache-2.0", apache, true},
		{"another license", "Apache-2.0", "Attribution 4.0 International\n\nCreative Commons Corporation", false},
		{"a recognized license other than the declared one", "MIT", apache, false},
		{"a license the command cannot recognize", "GPL-3.0-only", "GNU GENERAL PUBLIC LICENSE", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, root, "LICENSE", tc.text)
			dir := filepath.Join(t.TempDir(), "generated")
			_, warnings, err := Generate(root, t.TempDir(), Options{LicensePage: true, SoftwareLicense: tc.declared}, dir)
			if err != nil {
				t.Fatal(err)
			}
			page, _ := os.ReadFile(filepath.Join(dir, "legal", "license.md"))
			if got := strings.Contains(string(page), `file="LICENSE"`); got != tc.attached {
				t.Errorf("LICENSE attached: %v, want %v\n%s", got, tc.attached, page)
			}
			if !tc.attached && (len(warnings) != 1 || !strings.Contains(warnings[0], "LICENSE does not hold")) {
				t.Errorf("a LICENSE with another license must be named in a warning: %v", warnings)
			}
		})
	}
}

func TestExplicitFilesAreReadAndMustExist(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "legal/MIT.txt", "the mit text")
	dir := filepath.Join(t.TempDir(), "generated")
	_, _, err := Generate(root, t.TempDir(), Options{LicensePage: true, SoftwareLicense: "MIT", Files: map[string]string{"MIT": "legal/MIT.txt"}}, dir)
	if err != nil {
		t.Fatal(err)
	}
	page, _ := os.ReadFile(filepath.Join(dir, "legal", "license.md"))
	if !strings.Contains(string(page), `file="MIT.txt"`) || !strings.Contains(string(page), `text="`+base64.StdEncoding.EncodeToString([]byte("the mit text"))+`"`) {
		t.Errorf("the named file is the card's text:\n%s", page)
	}
	_, _, err = Generate(root, t.TempDir(), Options{LicensePage: true, SoftwareLicense: "MIT", Files: map[string]string{"MIT": "missing.txt"}}, dir)
	if err == nil || !strings.Contains(err.Error(), "legal.license.files.MIT") {
		t.Errorf("a named file that does not exist is an error naming its key: %v", err)
	}
}

func TestDeclaredLicenseWithoutItsFileWarns(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "LICENSE-MIT", "mit")
	dir := filepath.Join(t.TempDir(), "generated")
	_, warnings, err := Generate(root, t.TempDir(), Options{LicensePage: true, SoftwareLicense: "MIT OR Apache-2.0"}, dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "Apache-2.0") {
		t.Errorf("a declared license without a file must be named in a warning: %v", warnings)
	}
}

func TestCookiePageStatesWhatIsStoredForEachSearchBackend(t *testing.T) {
	content := CookiePage(CookieInput{RenderMode: "static", SearchBackend: "content"}, "privacy@example.org")
	for _, want := range []string{"This site sets no cookies.", "`nuxt-color-mode`", "`docyard-reader-color-mode`", "`content_`"} {
		if !strings.Contains(content, want) {
			t.Errorf("content search: page lacks %q:\n%s", want, content)
		}
	}
	algolia := CookiePage(CookieInput{RenderMode: "static", SearchBackend: "algolia"}, "privacy@example.org")
	for _, want := range []string{"__DOCSEARCH_RECENT_SEARCHES__", "**Algolia**"} {
		if !strings.Contains(algolia, want) {
			t.Errorf("algolia: page lacks %q:\n%s", want, algolia)
		}
	}
	if strings.Contains(algolia, "`content_`") {
		t.Error("the content search cache is not stored with another backend")
	}
}

func TestCookiePageNamesTheFontsHost(t *testing.T) {
	google := CookiePage(CookieInput{FontsHost: "fonts.googleapis.com"}, "x")
	if !strings.Contains(google, "**Google Fonts**") || !strings.Contains(google, "fonts.gstatic.com") {
		t.Errorf("Google Fonts by name:\n%s", google)
	}
	other := CookiePage(CookieInput{FontsHost: "fonts.example.org"}, "x")
	if strings.Contains(other, "Google") || !strings.Contains(other, "`fonts.example.org`") {
		t.Errorf("another host by its name:\n%s", other)
	}
	local := CookiePage(CookieInput{}, "x")
	if strings.Contains(local, "typeface") {
		t.Errorf("fonts the site serves itself are no other service:\n%s", local)
	}
}

func TestCookiePageHasNoVerdictOrOperatorInstructions(t *testing.T) {
	page := CookiePage(CookieInput{RenderMode: "static", FontsHost: "fonts.googleapis.com"}, "privacy@example.org")
	for _, bad := range []string{"consent", "Before publishing", "legal advice", "EU law"} {
		if strings.Contains(page, bad) {
			t.Errorf("the reader's page must not contain %q:\n%s", bad, page)
		}
	}
}

func TestCookiePageDescribesServerLogsByRenderMode(t *testing.T) {
	static := CookiePage(CookieInput{RenderMode: "static"}, "x")
	if !strings.Contains(static, "The hosting provider may record each request") {
		t.Errorf("static site:\n%s", static)
	}
	server := CookiePage(CookieInput{RenderMode: "ssr"}, "x")
	if !strings.Contains(server, "The server that runs this site") {
		t.Errorf("ssr site:\n%s", server)
	}
}

func TestContactBecomesALink(t *testing.T) {
	cases := map[string]string{
		"privacy@example.org":         "[privacy@example.org](mailto:privacy@example.org)",
		"https://example.org/privacy": "<https://example.org/privacy>",
		"the operator, *by post*":     `the operator, \*by post\*`,
	}
	for contact, want := range cases {
		if got := contactText(contact); got != want {
			t.Errorf("contactText(%q) = %q, want %q", contact, got, want)
		}
	}
}

func TestReviewIsHedgedAndCoversFontsAndTheSearchCache(t *testing.T) {
	points := Review(CookieInput{SearchBackend: "content", FontsHost: "fonts.googleapis.com"})
	if len(points) != 2 {
		t.Fatalf("points %v", points)
	}
	if !strings.Contains(points[0], "Some EU courts and regulators") || strings.Contains(points[0], "is required") {
		t.Errorf("the fonts point states a reading, not a rule: %s", points[0])
	}
	if len(Review(CookieInput{SearchBackend: "pagefind"})) != 0 {
		t.Error("Pagefind with self-served fonts leaves nothing to review")
	}
}

func TestGenerateWritesPagesUnlessTheProjectHasThem(t *testing.T) {
	root := t.TempDir()
	content := filepath.Join(root, "docs")
	writeFile(t, root, "LICENSE", "text")
	// A project page counts whatever its extension and ordering prefixes.
	writeFile(t, content, "9.legal/2.cookies.mdoc", "the operator's own policy")
	dir := filepath.Join(t.TempDir(), "generated")
	written, warnings, err := Generate(root, content, Options{LicensePage: true, CookiePolicy: true, Contact: "x", Input: CookieInput{RenderMode: "static", FontsHost: "fonts.googleapis.com"}}, dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(written) != 1 || filepath.Base(written[0]) != "license.md" {
		t.Errorf("written %v; the license page only, because the project has its own cookie policy", written)
	}
	if len(warnings) != 0 {
		t.Errorf("the project's own cookie policy is not reviewed, got warnings %v", warnings)
	}
	writeFile(t, content, "legal/license.qmd", "the operator's own license page")
	written, _, err = Generate(root, content, Options{LicensePage: true}, dir)
	if err != nil || len(written) != 0 {
		t.Errorf("a project license page in .qmd keeps the generated one out: %v, %v", written, err)
	}
}

func TestGeneratedPolicyWarnsTheOperator(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "generated")
	_, warnings, err := Generate(t.TempDir(), t.TempDir(), Options{CookiePolicy: true, Contact: "x", Input: CookieInput{SearchBackend: "content", FontsHost: "fonts.googleapis.com"}}, dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 3 || !strings.Contains(warnings[2], "not legal advice") {
		t.Errorf("two review points and the reminder: %v", warnings)
	}
}

func TestLicenseFilesOutsideTheProjectAreRefused(t *testing.T) {
	outside := t.TempDir()
	writeFile(t, outside, "secret", "do not publish")
	root := t.TempDir()
	if err := os.Symlink(filepath.Join(outside, "secret"), filepath.Join(root, "LICENSE")); err != nil {
		t.Skip("symbolic links are not available:", err)
	}
	_, _, err := Generate(root, t.TempDir(), Options{LicensePage: true}, filepath.Join(t.TempDir(), "generated"))
	if err == nil || !strings.Contains(err.Error(), "outside the project") {
		t.Errorf("a link out of the project must be refused: %v", err)
	}
	writeFile(t, root, "legal/MIT.txt", "inside")
	if err := os.Symlink(filepath.Join(root, "legal", "MIT.txt"), filepath.Join(root, "LICENSE-MIT")); err != nil {
		t.Fatal(err)
	}
	if text, err := readProjectFile(root, "LICENSE-MIT"); err != nil || text != "inside" {
		t.Errorf("a link that stays inside is followed: %q, %v", text, err)
	}
}

func TestUnusualLicenseFileNamesAreFound(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "LICENSE.MIT", "mit text")
	dir := filepath.Join(t.TempDir(), "generated")
	_, warnings, err := Generate(root, t.TempDir(), Options{LicensePage: true, SoftwareLicense: "MIT"}, dir)
	if err != nil || len(warnings) != 0 {
		t.Fatalf("warnings %v, err %v", warnings, err)
	}
	page, _ := os.ReadFile(filepath.Join(dir, "legal", "license.md"))
	if !strings.Contains(string(page), `file="LICENSE.MIT"`) {
		t.Errorf("LICENSE.MIT is one of the usual names:\n%s", page)
	}
}

func TestOnlyADocumentationLicenseWritesOnlyItsSection(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "generated")
	_, _, err := Generate(t.TempDir(), t.TempDir(), Options{LicensePage: true, DocumentationLicense: "CC-BY-4.0"}, dir)
	if err != nil {
		t.Fatal(err)
	}
	page, _ := os.ReadFile(filepath.Join(dir, "legal", "license.md"))
	if strings.Contains(string(page), "## Software") || !strings.Contains(string(page), "## Documentation") {
		t.Errorf("no software section without a software license:\n%s", page)
	}
}

func TestUnrecognizedLicenseDashFilesAreLeftOut(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "LICENSE", "The project license.")
	writeFile(t, root, "LICENSE-THIRD-PARTY", "Notices of bundled code.")
	dir := filepath.Join(t.TempDir(), "generated")
	if _, _, err := Generate(root, t.TempDir(), Options{LicensePage: true}, dir); err != nil {
		t.Fatal(err)
	}
	page, _ := os.ReadFile(filepath.Join(dir, "legal", "license.md"))
	if strings.Contains(string(page), "LICENSE-THIRD-PARTY") || !strings.Contains(string(page), `file="LICENSE"`) {
		t.Errorf("LICENSE only:\n%s", page)
	}
}

func TestGenerateWarnsWithoutALicenseFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "generated")
	written, warnings, err := Generate(t.TempDir(), t.TempDir(), Options{LicensePage: true}, dir)
	if err != nil || len(written) != 0 {
		t.Fatalf("written %v, %v", written, err)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "license file") {
		t.Errorf("warnings %v", warnings)
	}
}

func TestGenerateRemovesItsOwnStaleOutput(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "generated")
	writeFile(t, dir, "legal/old.md", "stale")
	if _, _, err := Generate(t.TempDir(), t.TempDir(), Options{}, dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "legal", "old.md")); err == nil {
		t.Error("a page from an earlier build remains")
	}
}

// A project page counts in every format the content collection reads.
func TestHasPageReadsEveryPageExtension(t *testing.T) {
	for _, ext := range contentfile.Extensions() {
		content := t.TempDir()
		writeFile(t, content, "3.legal/1.cookies"+ext, "the operator's own policy")
		if !hasPage(content, "legal/cookies") {
			t.Errorf("a cookie policy in %s is not found", ext)
		}
	}
}
