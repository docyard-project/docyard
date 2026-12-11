// Package pypi builds Python distributions with `uv build` and generates a
// static PEP 503 "simple" repository index for them, so wheels and sdists can
// be hosted alongside the documentation site and installed with
// `pip install --index-url` / `--extra-index-url`.
//
// See https://packaging.python.org/en/latest/specifications/simple-repository-api/
package pypi

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"regexp"

	"github.com/docyard-project/docyard/packages/docyard/internal/proc"
	"sort"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/tools"
)

// Artifact is a single distribution file (wheel or sdist), built locally or
// hosted by reference.
type Artifact struct {
	Filename string // e.g. mylib-1.0.0-py3-none-any.whl
	SHA256   string // lowercase hex digest of the file contents
	URL      string // set only for a prebuilt artifact: where pip downloads
	// it from. Empty means the file was copied to sit next to the generated
	// index, and the index links it with a relative href instead.
}

// Project is one normalized project and its artifacts.
type Project struct {
	Name       string // display name as declared by the consumer
	Normalized string // PEP 503 normalized name (also the directory name)
	IndexPath  string // subpath under the index root; "" is the root itself
	Artifacts  []Artifact
}

var normalizeRe = regexp.MustCompile(`[-_.]+`)

// NormalizeName applies PEP 503 name normalization: lowercase, then collapse
// every run of "-", "_" or "." into a single "-".
func NormalizeName(name string) string {
	return normalizeRe.ReplaceAllString(strings.ToLower(name), "-")
}

// distSuffixes are the built-distribution extensions uv can emit (wheel plus
// the sdist formats). Anything else in the build output is ignored.
var distSuffixes = []string{".whl", ".tar.gz", ".zip"}

func isDistFile(name string) bool {
	for _, s := range distSuffixes {
		if strings.HasSuffix(name, s) {
			return true
		}
	}
	return false
}

// BuildAll builds or hosts every configured package and returns one Project
// per (IndexPath, PEP 503 normalized name) pair. Packages that share both are
// treated as the same project and their artifacts are merged (rather than one
// silently overwriting the other's index page); packages that share a name
// but not an IndexPath get independent index trees, since IndexPath exists
// precisely to let pip tell such packages apart. configDir resolves relative
// Src paths; out is the index root the artifacts are written under.
func BuildAll(packages []config.Package, configDir, out string) ([]Project, error) {
	// Validate the whole set before building anything. An IndexPath that
	// escapes the index root, or two that collide on disk, must not be
	// discovered halfway through with artifacts already written out.
	if err := planLayout(packages, configDir); err != nil {
		return nil, err
	}

	order := make([]string, 0, len(packages))
	byKey := make(map[string]*Project, len(packages))

	for _, p := range packages {
		name := resolveName(p, configDir)
		var artifacts []Artifact
		switch {
		case p.Src != "" && len(p.Prebuilt) != 0:
			return nil, fmt.Errorf("package %q: src and prebuilt are mutually exclusive", name)
		case p.Src != "":
			built, err := buildFromSource(p, name, configDir, out)
			if err != nil {
				return nil, err
			}
			artifacts = built
		case len(p.Prebuilt) != 0:
			hosted, err := hostPrebuilt(p)
			if err != nil {
				return nil, err
			}
			artifacts = hosted
			fmt.Fprintf(os.Stderr, "docyard: hosting %s (%d prebuilt file(s))\n", name, len(artifacts))
		default:
			return nil, fmt.Errorf("package %q: exactly one of src or prebuilt is required", name)
		}

		norm := NormalizeName(name)
		key := p.IndexPath + "\x00" + norm
		proj, ok := byKey[key]
		if !ok {
			proj = &Project{Name: name, Normalized: norm, IndexPath: p.IndexPath}
			byKey[key] = proj
			order = append(order, key)
		} else if err := ensureNoHashConflict(proj, name, artifacts); err != nil {
			// The second build already overwrote the shared file on disk, so a
			// differing hash means the index would advertise a stale digest —
			// fail fast rather than ship a silent hash mismatch to pip.
			return nil, err
		}
		proj.Artifacts = mergeArtifacts(proj.Artifacts, artifacts)
	}

	projects := make([]Project, 0, len(order))
	for _, key := range order {
		projects = append(projects, *byKey[key])
	}
	return projects, nil
}

// resolveName is the display name a package is indexed under: p.Name, or —
// for a source build that leaves it empty — the basename of the resolved
// source directory. It reads no files, so the layout can be validated before
// anything is built.
func resolveName(p config.Package, configDir string) string {
	if p.Name != "" {
		return p.Name
	}
	if p.Src == "" {
		return ""
	}
	return filepath.Base(filepath.Clean(resolveSrc(p.Src, configDir)))
}

// resolveSrc makes a configured source path absolute against configDir.
func resolveSrc(src, configDir string) string {
	if filepath.IsAbs(src) {
		return src
	}
	return filepath.Join(configDir, src)
}

// buildFromSource resolves p.Src against configDir, builds it with uv into
// out/p.IndexPath, and returns its artifacts. name is the resolved display
// name (see resolveName).
func buildFromSource(p config.Package, name, configDir, out string) ([]Artifact, error) {
	src := resolveSrc(p.Src, configDir)
	artifacts, err := BuildProject(NormalizeName(name), src, filepath.Join(out, p.IndexPath))
	if err != nil {
		return nil, fmt.Errorf("build %q: %w", name, err)
	}
	fmt.Fprintf(os.Stderr, "docyard: built %s (%d file(s))\n", name, len(artifacts))
	return artifacts, nil
}

// hostPrebuilt validates p.Prebuilt and converts it to Artifacts hosted by
// reference: no build, no local copy, the index links straight to each URL.
func hostPrebuilt(p config.Package) ([]Artifact, error) {
	if p.Name == "" {
		return nil, fmt.Errorf("package with prebuilt artifacts: name is required")
	}
	artifacts := make([]Artifact, len(p.Prebuilt))
	for i, a := range p.Prebuilt {
		if a.Filename == "" || a.URL == "" || a.SHA256 == "" {
			return nil, fmt.Errorf(
				"package %q: prebuilt artifact %d needs filename, url and sha256", p.Name, i)
		}
		sum, err := normalizeSHA256(a.SHA256)
		if err != nil {
			return nil, fmt.Errorf("package %q: prebuilt artifact %d (%s): %w", p.Name, i, a.Filename, err)
		}
		artifacts[i] = Artifact{Filename: a.Filename, SHA256: sum, URL: a.URL}
	}
	sort.Slice(artifacts, func(i, j int) bool { return artifacts[i].Filename < artifacts[j].Filename })
	return artifacts, nil
}

// hexSHA256Re matches a bare 64-character hex SHA-256 digest, the only form
// PEP 503 hash fragments take.
var hexSHA256Re = regexp.MustCompile(`^[0-9a-f]{64}$`)

// normalizeSHA256 accepts a hex SHA-256 digest in either case and returns it
// lowercased, the form pip compares its own hexdigest against. Anything else
// is rejected here — most often a Nix SRI string ("sha256-<base64>=") pasted
// straight out of a flake, which is a perfectly good hash in the wrong
// encoding and would otherwise reach the consumer as an opaque
// "hashes do not match" failure on `pip install`, long after this build.
func normalizeSHA256(sum string) (string, error) {
	lower := strings.ToLower(sum)
	if !hexSHA256Re.MatchString(lower) {
		return "", fmt.Errorf(
			"sha256 %q is not a 64-character hex digest; convert an SRI hash with "+
				"`nix hash convert --hash-algo sha256 --to base16 <hash>`", sum)
	}
	return lower, nil
}

// validateIndexPath rejects an IndexPath that would not stay inside the index
// root. Both BuildProject and WriteIndex filepath.Join it onto the output
// directory, so "../../etc" writes outside the generated site. The
// configuration is validated too, but callers can build Package values of
// their own.
func validateIndexPath(indexPath string) error {
	if indexPath == "" {
		return nil
	}
	if filepath.IsAbs(indexPath) || strings.HasPrefix(indexPath, "/") || strings.HasPrefix(indexPath, "~") {
		return fmt.Errorf("index_path %q must be a relative path inside the index root", indexPath)
	}
	for _, seg := range strings.Split(filepath.ToSlash(indexPath), "/") {
		if seg == ".." {
			return fmt.Errorf(
				`index_path %q must not contain a ".." component; it would write outside the index root`,
				indexPath)
		}
	}
	return nil
}

// ensureNoIndexPathCollision rejects a set of projects whose directories
// overlap on disk. An IndexPath group writes its root project list to
// <indexPath>/index.html and each of its projects to
// <indexPath>/<normalized>/index.html, so an indexPath that equals another
// project's normalized name maps onto that project's directory and one of the
// two index.html files silently wins — leaving whichever lost uninstallable
// with a zero exit status.
func ensureNoIndexPathCollision(projects []Project) error {
	// Cleaned index-root directory → the IndexPath that produced it. The
	// index root itself is always written, so it participates too.
	roots := map[string]string{".": ""}
	for _, p := range projects {
		dir := filepath.Clean(filepath.Join(".", p.IndexPath))
		if prev, ok := roots[dir]; ok && prev != p.IndexPath {
			return fmt.Errorf(
				"indexPath %q and %q resolve to the same directory %q; give each variant its own subpath",
				prev, p.IndexPath, dir)
		}
		roots[dir] = p.IndexPath
	}
	for _, p := range projects {
		projDir := filepath.Clean(filepath.Join(".", p.IndexPath, p.Normalized))
		if ip, ok := roots[projDir]; ok {
			return fmt.Errorf(
				"package %q (indexPath %q) writes %s/, which is also the index root of indexPath %q; "+
					"the two would overwrite each other's index.html",
				p.Name, p.IndexPath, projDir, ip)
		}
	}
	return nil
}

// planLayout resolves every package to the directory it will occupy and
// validates the result, without building anything. Called before the first
// build so a rejected layout leaves no half-written output tree behind.
func planLayout(packages []config.Package, configDir string) error {
	planned := make([]Project, 0, len(packages))
	for _, p := range packages {
		if err := validateIndexPath(p.IndexPath); err != nil {
			return fmt.Errorf("package %q: %w", p.Name, err)
		}
		name := resolveName(p, configDir)
		if name == "" {
			// Nothing to place: the build loop reports the real problem
			// (neither src nor prebuilt, or a prebuilt entry with no name).
			continue
		}
		planned = append(planned, Project{
			Name: name, Normalized: NormalizeName(name), IndexPath: p.IndexPath,
		})
	}
	return ensureNoIndexPathCollision(planned)
}

// ensureNoHashConflict errors if add contains a filename already present in
// proj with a different hash — two projects that share a normalized name and a
// filename but not their contents cannot both be hosted (one overwrites the
// other on disk, leaving the index advertising a hash pip will reject).
func ensureNoHashConflict(proj *Project, name string, add []Artifact) error {
	byName := make(map[string]string, len(proj.Artifacts))
	for _, a := range proj.Artifacts {
		byName[a.Filename] = a.SHA256
	}
	for _, a := range add {
		if sum, ok := byName[a.Filename]; ok && sum != a.SHA256 {
			return fmt.Errorf(
				"package collision: %q and %q both produce %q with different contents",
				proj.Name, name, a.Filename)
		}
	}
	return nil
}

// mergeArtifacts appends add to existing, skipping any filename already present.
func mergeArtifacts(existing, add []Artifact) []Artifact {
	seen := make(map[string]bool, len(existing))
	for _, a := range existing {
		seen[a.Filename] = true
	}
	for _, a := range add {
		if !seen[a.Filename] {
			existing = append(existing, a)
			seen[a.Filename] = true
		}
	}
	return existing
}

// BuildProject runs `uv build` for the project rooted at projectSrc, producing
// both an sdist and a wheel, then copies the produced files into
// artifactDir/<normalized>/ and returns their names and hashes. normalized is
// the PEP 503 name, which is also the destination directory.
func BuildProject(normalized, projectSrc, artifactDir string) ([]Artifact, error) {
	tmp, err := os.MkdirTemp("", "docyard-uv-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)

	cmd := proc.Command(tools.Path("uv"), "build", "--sdist", "--wheel",
		"--out-dir", tmp, projectSrc)
	cmd.Stdout = os.Stderr // build progress is diagnostic, not data
	cmd.Stderr = os.Stderr
	if err := cmd.Run(fmt.Sprintf("uv build %q", projectSrc)); err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(tmp)
	if err != nil {
		return nil, err
	}

	destDir := filepath.Join(artifactDir, normalized)
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return nil, err
	}

	artifacts := make([]Artifact, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !isDistFile(e.Name()) {
			continue
		}
		fn := e.Name()
		sum, err := copyAndHash(filepath.Join(tmp, fn), filepath.Join(destDir, fn))
		if err != nil {
			return nil, err
		}
		artifacts = append(artifacts, Artifact{Filename: fn, SHA256: sum})
	}
	if len(artifacts) == 0 {
		return nil, fmt.Errorf("uv build %q produced no wheel or sdist", projectSrc)
	}
	sort.Slice(artifacts, func(i, j int) bool {
		return artifacts[i].Filename < artifacts[j].Filename
	})
	return artifacts, nil
}

// copyAndHash copies src to dst and returns the SHA-256 of the content.
func copyAndHash(src, dst string) (string, error) {
	in, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return "", err
	}
	defer out.Close() // safety net; the explicit Close below reports write errors

	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(out, h), in); err != nil {
		return "", err
	}
	if err := out.Close(); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// rootPage is the data a root project list renders from. Variants is set only
// for the index root itself; it names the subtrees that live below it.
type rootPage struct {
	Projects []Project
	Variants []string
}

// rootTmpl renders a PEP 503 root project list. Variants are deliberately
// rendered as text rather than links: the spec gives the root page one anchor
// per project, and an anchor to a variant subtree would read as a project
// named "cu128" to anything that parses this page mechanically. A human
// browsing the index still learns which subpaths exist, which is what the
// listing is for.
var rootTmpl = template.Must(template.New("root").Parse(`<!DOCTYPE html>
<html>
  <head>
    <meta name="pypi:repository-version" content="1.0">
    <title>Simple index</title>
  </head>
  <body>
{{- range .Projects }}
    <a href="{{ .Normalized }}/">{{ .Name }}</a>
{{- end }}
{{- if .Variants }}
    <p>Variant index trees &mdash; install from one with <code>--extra-index-url &lt;this URL&gt;/&lt;subpath&gt;/</code>:</p>
    <ul>
{{- range .Variants }}
      <li><code>{{ . }}/</code></li>
{{- end }}
    </ul>
{{- end }}
  </body>
</html>
`))

var projectTmpl = template.Must(template.New("project").Parse(`<!DOCTYPE html>
<html>
  <head>
    <meta name="pypi:repository-version" content="1.0">
    <title>Links for {{ .Name }}</title>
  </head>
  <body>
    <h1>Links for {{ .Name }}</h1>
{{- range .Artifacts }}
    <a href="{{ if .URL }}{{ .URL }}{{ else }}{{ .Filename }}{{ end }}#sha256={{ .SHA256 }}">{{ .Filename }}</a><br>
{{- end }}
  </body>
</html>
`))

// WriteIndex writes a PEP 503 simple repository tree into outDir, one root
// per distinct IndexPath among projects:
//
//	outDir/[<indexPath>/]index.html                  root project list
//	outDir/[<indexPath>/]<normalized>/index.html      per-project file list
//
// The empty IndexPath writes directly to outDir, matching every
// single-package configuration that predates IndexPath. outDir/index.html is
// written unconditionally, even when every project declares an IndexPath and
// nothing lives at the root: the index root is the URL the docs tell
// consumers to point pip at, and a missing file there makes it a 404 instead
// of an empty-but-valid index that names the variant subtrees.
//
// A locally built artifact's file already lives next to its per-project
// index.html (BuildProject placed it there) and is linked with a relative
// href; a prebuilt artifact links straight to its URL, so nothing is copied
// for it.
func WriteIndex(outDir string, projects []Project) error {
	for _, p := range projects {
		if err := validateIndexPath(p.IndexPath); err != nil {
			return fmt.Errorf("package %q: %w", p.Name, err)
		}
	}
	if err := ensureNoIndexPathCollision(projects); err != nil {
		return err
	}

	order := make([]string, 0, len(projects)+1)
	byIndexPath := make(map[string][]Project, len(projects)+1)
	// Seed the root so it is emitted even with no project of its own.
	order = append(order, "")
	byIndexPath[""] = nil
	for _, p := range projects {
		if _, ok := byIndexPath[p.IndexPath]; !ok {
			order = append(order, p.IndexPath)
		}
		byIndexPath[p.IndexPath] = append(byIndexPath[p.IndexPath], p)
	}
	sort.Strings(order)

	variants := make([]string, 0, len(order))
	for _, indexPath := range order {
		if indexPath != "" {
			variants = append(variants, indexPath)
		}
	}

	for _, indexPath := range order {
		dir := filepath.Join(outDir, indexPath)
		group := byIndexPath[indexPath]
		sort.Slice(group, func(i, j int) bool { return group[i].Normalized < group[j].Normalized })

		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		page := rootPage{Projects: group}
		if indexPath == "" {
			page.Variants = variants
		}
		if err := renderFile(filepath.Join(dir, "index.html"), rootTmpl, page); err != nil {
			return err
		}
		for _, p := range group {
			projDir := filepath.Join(dir, p.Normalized)
			if err := os.MkdirAll(projDir, 0o755); err != nil {
				return err
			}
			if err := renderFile(filepath.Join(projDir, "index.html"), projectTmpl, p); err != nil {
				return err
			}
		}
	}
	return nil
}

func renderFile(path string, tmpl *template.Template, data any) error {
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}
