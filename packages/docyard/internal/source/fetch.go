package source

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/docyard-project/docyard/packages/docyard/internal/proc"
)

// Ref is one version a source offers.
type Ref struct {
	// Name is the tag or release version as the source writes it ("v2.0.3",
	// "2.0.3"), or a branch name.
	Name string
	// Commit is the commit a git tag or branch points at; "" for a registry.
	Commit string
	// Branch marks a git branch.
	Branch bool
}

// Fetched is a source made local.
type Fetched struct {
	// Root is the directory holding the fetched tree; source links are
	// relative to it.
	Root string
	// Path is what the extractor reads: Root joined with the spec's #path, or
	// for npm without one, the package's types entry.
	Path string
	// Rev is the commit of a git source, or of a local path read at a ref;
	// "" otherwise.
	Rev string
	// Top is the top of the fetched tree, the directory in the cache that
	// holds it; "" for a local path read in place.
	Top string
	// Checksum is the digest of a registry release's download:
	// "sha256:<lowercase hex>" for PyPI and crates.io,
	// the integrity npm publishes ("sha512-<base64>") for npm,
	// and "" for git, https, and local sources.
	Checksum string
}

// The registries' addresses. Tests point them at local servers.
var (
	PyPIURL        = "https://pypi.org"
	NPMURL         = "https://registry.npmjs.org"
	CratesIndexURL = "https://index.crates.io"
)

// HTTPClient makes every request. A registry that does not start answering
// within a minute, or a download that takes longer than proc's deadline for
// a subprocess, fails instead of hanging the build. A redirect is followed
// only to another https address. Tests replace it to reach a local https
// server.
var HTTPClient = func() *http.Client {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.ResponseHeaderTimeout = time.Minute
	return &http.Client{Transport: t, Timeout: proc.Timeout(), CheckRedirect: httpsRedirect}
}()

// httpsRedirect refuses a redirect to an address that is not https, and
// stops after 10 redirects as the default policy does.
func httpsRedirect(req *http.Request, via []*http.Request) error {
	if req.URL.Scheme != "https" {
		return fmt.Errorf("refusing the redirect to %s, which is not https", req.URL)
	}
	if len(via) >= 10 {
		return errors.New("stopped after 10 redirects")
	}
	return nil
}

// The most a source may take. Tests lower them.
var (
	// maxDownload bounds one downloaded file: a release archive or a wheel.
	maxDownload int64 = 1 << 30
	// maxDocument bounds registry metadata and an OpenAPI document.
	maxDocument int64 = 256 << 20
	// maxArchiveSize bounds the bytes an archive unpacks to.
	maxArchiveSize int64 = 4 << 30
	// maxArchiveEntries bounds the entries of an archive.
	maxArchiveEntries = 200000
)

// size writes a byte count for messages: "256 MiB", or "1000 bytes".
func size(n int64) string {
	for _, u := range []struct {
		unit  string
		bytes int64
	}{{"GiB", 1 << 30}, {"MiB", 1 << 20}, {"KiB", 1 << 10}} {
		if n >= u.bytes && n%u.bytes == 0 {
			return fmt.Sprintf("%d %s", n/u.bytes, u.unit)
		}
	}
	if n == 1 {
		return "1 byte"
	}
	return fmt.Sprintf("%d bytes", n)
}

// copyAtMost copies r to w and fails when r holds more than limit bytes.
func copyAtMost(w io.Writer, r io.Reader, limit int64, url string) error {
	n, err := io.Copy(w, io.LimitReader(r, limit+1))
	if err != nil {
		return fmt.Errorf("GET %s: %w", url, err)
	}
	if n > limit {
		return fmt.Errorf("GET %s: the answer is larger than %s", url, size(limit))
	}
	return nil
}

// readDocument reads a registry answer or an OpenAPI document into memory.
func readDocument(r io.Reader, url string) ([]byte, error) {
	var buf bytes.Buffer
	if err := copyAtMost(&buf, r, maxDocument, url); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// versionPattern is what a version may look like before it names a cache
// directory: no path separators and no "..".
var versionPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+!-]*$`)

func checkVersion(s Spec, version string) error {
	if !versionPattern.MatchString(version) || strings.Contains(version, "..") {
		return fmt.Errorf("%s: %q is not a version", at(s), version)
	}
	return nil
}

// languages are the API languages a registry or https source can hold.
var languages = map[Kind]string{KindPyPI: "python", KindNPM: "typescript", KindCrates: "rust", KindHTTPS: "openapi"}

// Refs lists what a source offers: tags and branches for git (git ls-remote
// for a repository; the tags and branches of repo, the project root, for a
// local path), releases for a registry, leaving out yanked ones. An https
// source offers none.
func Refs(s Spec, repo string) ([]Ref, error) {
	switch s.Kind {
	case KindPath:
		return localRefs(repo)
	case KindGit:
		return remoteRefs(s.URL)
	case KindPyPI:
		return pypiRefs(s)
	case KindNPM:
		return npmRefs(s)
	case KindCrates:
		return cratesRefs(s)
	}
	return nil, fmt.Errorf("%s: an https source offers no versions", s)
}

// Fetch makes the source local at version: a release, tag, branch, or
// commit; "" means the spec's own version. language is the API's language.
// Downloads are kept in cacheDir, one directory per release or commit, and
// reused. A local path without a version is the path itself, resolved
// against repo; at a version it is the tree of that git ref of repo.
func Fetch(s Spec, version, language, repo, cacheDir string) (Fetched, error) {
	return fetch(s, version, language, repo, cacheDir, "")
}

// FetchPinned is Fetch for a registry release whose checksum docyard.lock
// records as checksum. A cached entry with another checksum is a miss. On a
// miss the registry's metadata is read first, and when the registry now
// publishes another checksum for the file Fetch would read, FetchPinned fails
// with a *ChangedError before downloading anything, so nothing the lock does
// not record enters the cache.
func FetchPinned(s Spec, version, checksum, language, cacheDir string) (Fetched, error) {
	if s.Kind != KindPyPI && s.Kind != KindNPM && s.Kind != KindCrates {
		return Fetched{}, fmt.Errorf("%s is not a registry source", s)
	}
	if version == "" || checksum == "" {
		return Fetched{}, fmt.Errorf("%s: a pinned fetch needs a version and a checksum", s)
	}
	return fetch(s, version, language, "", cacheDir, checksum)
}

// Published is the checksum the registry publishes now for the file of a
// registry release that Fetch reads; for PyPI, the file it would choose among
// the release's files today. It reads the registry's metadata and downloads
// nothing.
func Published(s Spec, version string) (string, error) {
	if err := checkVersion(s, version); err != nil {
		return "", err
	}
	name := label(s, version)
	var sum string
	var err error
	switch s.Kind {
	case KindPyPI:
		_, sum, err = pypiDownload(s, version, name)
	case KindNPM:
		_, sum, err = npmRelease(s, version, name)
	case KindCrates:
		_, sum, err = crateRelease(s, version, name)
	default:
		return "", fmt.Errorf("%s is not a registry source", s)
	}
	return sum, err
}

// ChangedError is the error of FetchPinned for a release whose registry now
// publishes another checksum than the pinned one.
type ChangedError struct {
	// Release names the release: "pypi:demo@1.0".
	Release string
	// Published is the checksum the registry publishes now.
	Published string
	// Pinned is the checksum the fetch was pinned to.
	Pinned string
}

func (e *ChangedError) Error() string {
	return fmt.Sprintf("%s: the registry publishes the checksum %s for it, not %s", e.Release, e.Published, e.Pinned)
}

// changed checks, before a pinned release is downloaded, that the registry
// still publishes the pinned checksum want; want "" pins nothing.
func changed(name, published, want string) error {
	if want != "" && published != want {
		return &ChangedError{Release: name, Published: published, Pinned: want}
	}
	return nil
}

// fetch is Fetch, for a registry release whose checksum must be want when
// want is not empty.
func fetch(s Spec, version, language, repo, cacheDir, want string) (Fetched, error) {
	if version == "" {
		version = s.Version
	}
	if lang, ok := languages[s.Kind]; ok && lang != language {
		return Fetched{}, fmt.Errorf("%s: %s sources hold %s APIs, not %s", s, s.Kind, lang, language)
	}
	switch s.Kind {
	case KindPath:
		if version == "" {
			root, err := filepath.Abs(repo)
			if err != nil {
				return Fetched{}, err
			}
			return Fetched{Root: root, Path: resolve(root, s.Path)}, nil
		}
		return fetchLocal(s, version, repo, cacheDir)
	case KindHTTPS:
		return fetchHTTPS(s, cacheDir)
	}
	if version == "" {
		return Fetched{}, fmt.Errorf("%s: a %s source needs a version", s, s.Kind)
	}
	if s.Kind != KindGit {
		if err := checkVersion(s, version); err != nil {
			return Fetched{}, err
		}
	}
	var f Fetched
	var err error
	switch s.Kind {
	case KindGit:
		f, err = fetchGit(s, version, cacheDir)
	case KindPyPI:
		f, err = fetchPyPI(s, version, cacheDir, want)
	case KindNPM:
		f, err = fetchNPM(s, version, cacheDir, want)
	case KindCrates:
		f, err = fetchCrate(s, version, cacheDir, want)
	default:
		return Fetched{}, fmt.Errorf("%s: unknown source kind %q", s, s.Kind)
	}
	if err != nil {
		return Fetched{}, err
	}
	if s.Sub != "" {
		if _, err := os.Stat(f.Path); err != nil {
			return Fetched{}, fmt.Errorf("%s does not contain %s", label(s, version), s.Sub)
		}
	}
	return f, nil
}

// at names the source without its version and path, for messages.
func at(s Spec) string {
	s.Version, s.Sub = "", ""
	return s.String()
}

// label names a source at a version, for messages: "pypi:demo@1.0".
func label(s Spec, version string) string { return at(s) + "@" + version }

func resolve(root, p string) string {
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	return filepath.Join(root, filepath.FromSlash(p))
}

// cached makes dir by running fill on a new temporary directory beside it
// and renaming that into place once fill succeeds, so dir exists only when
// complete. An existing dir is complete and left as is.
func cached(dir string, fill func(tmp string) error) error {
	parent := filepath.Dir(dir)
	removeStale(parent)
	if _, err := os.Stat(dir); err == nil {
		return nil
	}
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(parent, ".tmp-*")
	if err != nil {
		return err
	}
	if err := fill(tmp); err != nil {
		os.RemoveAll(tmp)
		return err
	}
	if err := os.Rename(tmp, dir); err != nil {
		os.RemoveAll(tmp)
		// Another run published the same directory first.
		if _, statErr := os.Stat(dir); statErr == nil {
			return nil
		}
		return err
	}
	return nil
}

// cachedRelease makes the cache entry dir of a registry release and returns
// the directory holding its tree and the release's checksum. The entry holds
// the tree in dir/tree and the checksum in dir/checksum; it is filled in a
// temporary directory beside dir and renamed into place in one step, so dir
// is complete or absent. fill unpacks the release into the tree directory it
// is given and returns the checksum of the download it checked.
//
// An entry without a checksum it can read is a miss and is replaced: one kept
// by Docyard 1.0.7 or earlier holds the tree in dir itself. So is an entry
// whose checksum is not want, when want is not empty. A miss that cannot
// reach the registry says to run once with network access.
func cachedRelease(dir, want string, fill func(tree string) (string, error)) (string, string, error) {
	tree := filepath.Join(dir, "tree")
	kept, complete := keptRelease(dir)
	if complete && (want == "" || kept == want) {
		return tree, kept, nil
	}
	parent := filepath.Dir(dir)
	removeStale(parent)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return "", "", err
	}
	tmp, err := os.MkdirTemp(parent, ".tmp-*")
	if err != nil {
		return "", "", err
	}
	defer os.RemoveAll(tmp)
	if err := os.Mkdir(filepath.Join(tmp, "tree"), 0o755); err != nil {
		return "", "", err
	}
	sum, err := fill(filepath.Join(tmp, "tree"))
	if err != nil {
		if unreachable(err) {
			_, statErr := os.Lstat(dir)
			switch {
			case complete:
				err = fmt.Errorf("%w; the source cache holds this release with the checksum %s, not %s, so it must be downloaded: run once with network access", err, kept, want)
			case statErr == nil:
				err = fmt.Errorf("%w; the source cache holds this release as Docyard 1.0.7 or earlier kept it, without its checksum, so it must be downloaded again: run once with network access", err)
			default:
				err = fmt.Errorf("%w; the source cache does not hold this release, so it must be downloaded: run once with network access", err)
			}
		}
		return "", "", err
	}
	if err := os.WriteFile(filepath.Join(tmp, "checksum"), []byte(sum+"\n"), 0o644); err != nil {
		return "", "", err
	}
	if err := publish(tmp, dir, sum); err != nil {
		return "", "", err
	}
	return tree, sum, nil
}

// keptRelease returns the checksum of the complete cache entry dir of a
// registry release: a tree directory and a checksum file holding a checksum.
func keptRelease(dir string) (string, bool) {
	b, err := os.ReadFile(filepath.Join(dir, "checksum"))
	if err != nil {
		return "", false
	}
	sum := strings.TrimSpace(string(b))
	if !isChecksum(sum) || !dirExists(filepath.Join(dir, "tree")) {
		return "", false
	}
	return sum, true
}

// unreachable reports whether err is a failure to reach the registry at all:
// a refused or failed connection, a name that does not resolve, or a
// timeout. A refused redirect or a TLS failure is not.
func unreachable(err error) bool {
	var opErr *net.OpError
	var dnsErr *net.DNSError
	var netErr net.Error
	return errors.As(err, &opErr) || errors.As(err, &dnsErr) || (errors.As(err, &netErr) && netErr.Timeout())
}

// moveAside moves an entry out of the way. Tests replace it.
var moveAside = os.Rename

// publish renames the filled entry tmp, whose checksum is sum, to dir.
// Whatever is at dir and is not a complete entry with sum, such as a release
// kept by an earlier Docyard, is moved aside and removed. When another run
// publishes the same release first, its entry stands, also when it does so
// just before its place is cleared: what was moved aside is then put back.
func publish(tmp, dir, sum string) error {
	var err error
	for range 3 {
		if err = os.Rename(tmp, dir); err == nil {
			return nil
		}
		if kept, ok := keptRelease(dir); ok && kept == sum {
			return nil
		}
		aside, mkErr := os.MkdirTemp(filepath.Dir(dir), ".tmp-*")
		if mkErr != nil {
			return mkErr
		}
		old := filepath.Join(aside, "old")
		if mvErr := moveAside(dir, old); mvErr != nil && !errors.Is(mvErr, fs.ErrNotExist) {
			os.RemoveAll(aside)
			return mvErr
		}
		if kept, ok := keptRelease(old); ok && kept == sum && os.Rename(old, dir) == nil {
			os.RemoveAll(aside)
			return nil
		}
		os.RemoveAll(aside)
	}
	return err
}

// sha256Checksum is the checksum of a release whose registry publishes the
// sha256 hex digest digest, in either case: "sha256:<lowercase hex>".
func sha256Checksum(name, registry, digest string) (string, error) {
	b, err := hex.DecodeString(digest)
	if err != nil || len(b) != sha256.Size {
		return "", fmt.Errorf("%s: %s publishes the sha256 %q, which is not a sha256 digest", name, registry, digest)
	}
	return "sha256:" + hex.EncodeToString(b), nil
}

// isChecksum reports whether s is a checksum as cachedRelease keeps it.
func isChecksum(s string) bool {
	if hexDigest, ok := strings.CutPrefix(s, "sha256:"); ok {
		got, err := sha256Checksum("", "", hexDigest)
		return err == nil && got == s
	}
	got, err := sha512Integrity("", s)
	return err == nil && got == s
}

// staleAge is how old a temporary file or directory in the source cache must
// be before it counts as left behind by a run that was killed. A step under
// proc's deadline ends before its directories are that old; a step without
// one, such as a git fetch, keeps them fresh (see keepFresh).
func staleAge() time.Duration { return max(time.Hour, 2*proc.Timeout()) }

// freshEvery is how often keepFresh touches its directories, far below
// staleAge.
var freshEvery = time.Minute

// keepFresh sets the modification time of each of dirs to now every
// freshEvery until stop is called, so that removeStale in another run does
// not take the temporary directories of a step without a deadline for ones
// a killed run left behind.
func keepFresh(dirs ...string) (stop func()) {
	done := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		tick := time.NewTicker(freshEvery)
		defer tick.Stop()
		for {
			select {
			case <-done:
				return
			case now := <-tick.C:
				for _, dir := range dirs {
					_ = os.Chtimes(dir, now, now)
				}
			}
		}
	}()
	return func() {
		close(done)
		wg.Wait()
	}
}

// removeStale removes the temporary files and directories in dir that a
// killed run left behind.
func removeStale(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	cutoff := time.Now().Add(-staleAge())
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), ".tmp-") {
			continue
		}
		if info, err := e.Info(); err == nil && info.ModTime().Before(cutoff) {
			_ = os.RemoveAll(filepath.Join(dir, e.Name()))
		}
	}
}

// errNotFound marks a 404 from a registry.
var errNotFound = errors.New("not found")

// get fetches url into memory, for registry metadata.
func get(url string) ([]byte, error) {
	resp, err := request(url, "")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return readDocument(resp.Body, url)
}

func request(url, accept string) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	resp, err := HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		if resp.StatusCode == http.StatusNotFound {
			return nil, fmt.Errorf("GET %s: %w (404)", url, errNotFound)
		}
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	return resp, nil
}

// download writes url to a temporary file in dir, hashing it with h on the
// way. The caller removes the file.
func download(url, dir string, h hash.Hash) (string, []byte, error) {
	resp, err := request(url, "")
	if err != nil {
		return "", nil, err
	}
	defer resp.Body.Close()
	f, err := os.CreateTemp(dir, ".tmp-download-*")
	if err != nil {
		return "", nil, err
	}
	err = copyAtMost(io.MultiWriter(f, h), resp.Body, maxDownload, url)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(f.Name())
		return "", nil, err
	}
	return f.Name(), h.Sum(nil), nil
}

// fetchArchive downloads url, checks it against want, a checksum from
// sha256Checksum, and unpacks it into dir with unpack. It returns the
// checksum of the download. Errors name the source as name.
func fetchArchive(name, url, want, dir string, unpack func(file, dir string) error) (string, error) {
	file, sum, err := download(url, filepath.Dir(dir), sha256.New())
	if err != nil {
		return "", fmt.Errorf("%s: %w", name, err)
	}
	defer os.Remove(file)
	got := "sha256:" + hex.EncodeToString(sum)
	if got != want {
		return "", fmt.Errorf("%s: the download from %s has %s, but the registry publishes %s", name, url, got, want)
	}
	if err := unpack(file, dir); err != nil {
		return "", fmt.Errorf("%s: %w", name, err)
	}
	return got, nil
}

// shortHash is a file-name-safe key for an arbitrary string.
func shortHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:8])
}
