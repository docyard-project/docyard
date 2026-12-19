// Package versions finds past releases from git tags and reads their content.
package versions

import (
	"archive/tar"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/proc"
	"github.com/docyard-project/docyard/packages/docyard/internal/tools"
)

// Slot is one resolved version. Its JSON form is what the site reads from
// DOCYARD_VERSIONS.
type Slot struct {
	Slug       string `json:"slug"`
	Tag        string `json:"tag"`
	ContentDir string `json:"contentDir,omitempty"`
}

// Options select the tags that become versions.
type Options struct {
	Dir         string // a directory inside the repository
	Filter      string // regular expression applied to tags
	Granularity string // "major" | "minor" | "patch"
	Exclude     []string
}

// Extract writes the content directory of every slot's tag to out/<slug> and
// returns the slots that could be written, with ContentDir set. A tag without
// that directory is reported to warn and left out.
func Extract(dir string, slots []Slot, contentPath, out string, warn io.Writer) ([]Slot, error) {
	if err := os.MkdirAll(out, 0o755); err != nil {
		return nil, fmt.Errorf("create output dir: %w", err)
	}
	extracted := make([]Slot, 0, len(slots))
	for _, s := range slots {
		destDir := filepath.Join(out, s.Slug)
		if err := os.MkdirAll(destDir, 0o755); err != nil {
			return nil, err
		}
		if err := gitArchiveExtract(dir, s.Tag, contentPath, destDir); err != nil {
			fmt.Fprintf(warn, "docyard: skipping version %s: %v\n", s.Tag, err)
			os.RemoveAll(destDir)
			continue
		}
		s.ContentDir = destDir
		extracted = append(extracted, s)
	}
	return extracted, nil
}

// semverTag holds a parsed semantic version.
type semverTag struct {
	major, minor, patch int
	prerelease          string
	raw                 string
}

func parseSemver(tag string) (semverTag, bool) {
	s := strings.TrimPrefix(tag, "v")
	// Strip build metadata (e.g. "+build.1") before splitting.
	s = strings.SplitN(s, "+", 2)[0]
	parts := strings.SplitN(s, ".", 3)
	if len(parts) != 3 {
		return semverTag{}, false
	}
	// Strip any pre-release suffix from the patch segment.
	patchAndPre := strings.SplitN(parts[2], "-", 2)
	patchStr := patchAndPre[0]
	var prerelease string
	if len(patchAndPre) > 1 {
		prerelease = patchAndPre[1]
	}
	major, err1 := strconv.Atoi(parts[0])
	minor, err2 := strconv.Atoi(parts[1])
	patch, err3 := strconv.Atoi(patchStr)
	if err1 != nil || err2 != nil || err3 != nil {
		return semverTag{}, false
	}
	return semverTag{major: major, minor: minor, patch: patch, prerelease: prerelease, raw: tag}, true
}

func cmpSemver(a, b semverTag) int {
	if a.major != b.major {
		return a.major - b.major
	}
	if a.minor != b.minor {
		return a.minor - b.minor
	}
	if a.patch != b.patch {
		return a.patch - b.patch
	}
	// Equal numeric version: stable beats pre-release; both pre-release → semver order.
	aIsPre := a.prerelease != ""
	bIsPre := b.prerelease != ""
	if aIsPre && !bIsPre {
		return -1
	}
	if !aIsPre && bIsPre {
		return 1
	}
	if aIsPre && bIsPre {
		return comparePreRelease(a.prerelease, b.prerelease)
	}
	return 0
}

func isNumeric(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func comparePreRelease(a, b string) int {
	if a == b {
		return 0
	}
	aParts := strings.Split(a, ".")
	bParts := strings.Split(b, ".")

	for i := 0; i < len(aParts) && i < len(bParts); i++ {
		aPart := aParts[i]
		bPart := bParts[i]

		if aPart == bPart {
			continue
		}

		aIsNum := isNumeric(aPart)
		bIsNum := isNumeric(bPart)

		if aIsNum && bIsNum {
			aNorm := strings.TrimLeft(aPart, "0")
			bNorm := strings.TrimLeft(bPart, "0")
			if len(aNorm) != len(bNorm) {
				return len(aNorm) - len(bNorm)
			}
			if aNorm < bNorm {
				return -1
			}
			if aNorm > bNorm {
				return 1
			}
			continue
		}

		if aIsNum && !bIsNum {
			return -1 // Numeric identifiers have lower precedence than non-numeric identifiers
		}
		if !aIsNum && bIsNum {
			return 1 // Non-numeric identifiers have higher precedence
		}

		// Both are non-numeric: compare lexicographically
		if aPart < bPart {
			return -1
		}
		return 1
	}

	// If all compared parts are equal, the one with more parts is greater (higher precedence)
	return len(aParts) - len(bParts)
}

func tagToSlug(sv semverTag, granularity string) string {
	switch granularity {
	case "major":
		return fmt.Sprintf("v%d", sv.major)
	case "patch":
		return sv.raw
	default: // minor
		return fmt.Sprintf("v%d.%d", sv.major, sv.minor)
	}
}

// Discover reads the repository's tags, groups them by granularity, keeps the
// highest release of each group, and returns them newest first.
func Discover(o Options) ([]Slot, error) {
	list := proc.Command(tools.Path("git"), "tag", "-l")
	list.Dir = o.Dir
	out, err := list.Output("git tag -l")
	if err != nil {
		return nil, err
	}

	filterRe, err := regexp.Compile(o.Filter)
	if err != nil {
		return nil, fmt.Errorf("invalid tag filter: %w", err)
	}

	disabledSet := make(map[string]bool, len(o.Exclude))
	for _, d := range o.Exclude {
		disabledSet[d] = true
	}

	// Group by slug → pick representative (highest semver).
	groups := make(map[string]semverTag)
	for _, rawTag := range strings.Fields(string(out)) {
		if !filterRe.MatchString(rawTag) {
			continue
		}
		sv, ok := parseSemver(rawTag)
		if !ok {
			continue
		}
		slug := tagToSlug(sv, o.Granularity)
		if existing, has := groups[slug]; !has || cmpSemver(sv, existing) > 0 {
			groups[slug] = sv
		}
	}

	// Collect and sort descending.
	type pair struct {
		slug string
		sv   semverTag
	}
	pairs := make([]pair, 0, len(groups))
	for slug, sv := range groups {
		pairs = append(pairs, pair{slug, sv})
	}
	sort.Slice(pairs, func(i, j int) bool {
		return cmpSemver(pairs[i].sv, pairs[j].sv) > 0 // descending
	})

	slots := make([]Slot, 0, len(pairs))
	for _, p := range pairs {
		if disabledSet[p.slug] {
			continue
		}
		slots = append(slots, Slot{Slug: p.slug, Tag: p.sv.raw})
	}
	return slots, nil
}

// gitArchiveExtract streams `git archive` through archive/tar and writes files
// under destDir, stripping the contentPath prefix. When contentPath is empty
// or ".", the entire repository tree is archived with no stripping.
func gitArchiveExtract(dir, tag, contentPath, destDir string) error {
	contentPath = strings.TrimSuffix(strings.TrimPrefix(contentPath, "./"), "/")

	var cmdArgs []string
	var stripDepth int
	if contentPath == "" || contentPath == "." {
		// Archive the full tree; no prefix to strip.
		cmdArgs = []string{"archive", tag}
		stripDepth = 0
	} else {
		// Archive only the specified sub-directory; strip its path prefix.
		cmdArgs = []string{"archive", tag, "--", contentPath}
		stripDepth = strings.Count(contentPath, "/") + 1
	}

	cmd := proc.Command(tools.Path("git"), cmdArgs...)
	cmd.Dir = dir
	cmd.Stderr = os.Stderr
	stdout, pipe := io.Pipe()
	cmd.Stdout = pipe
	done := make(chan error, 1)
	go func() {
		err := cmd.Run("git archive")
		// The archive ends here; an error of git's is returned below.
		pipe.Close()
		done <- err
	}()

	// On an early return, stop git and wait for it: closing the reader ends
	// the copy of git's output, and Close kills git, which may be blocked
	// writing to it.
	var completed bool
	defer func() {
		if !completed {
			stdout.Close()
			cmd.Close()
			<-done
		}
	}()

	tr := tar.NewReader(stdout)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("read archive: %w", err)
		}

		var rel string
		if stripDepth == 0 {
			rel = hdr.Name
		} else {
			// Strip the contentPath prefix components.
			parts := strings.SplitN(hdr.Name, "/", stripDepth+1)
			if len(parts) <= stripDepth {
				continue // directory entry for the prefix itself
			}
			rel = parts[stripDepth]
		}
		if rel == "" {
			continue
		}
		dest := filepath.Join(destDir, filepath.FromSlash(rel))
		if !strings.HasPrefix(filepath.Clean(dest), filepath.Clean(destDir)+string(filepath.Separator)) {
			return fmt.Errorf("illegal file path in archive: %s", rel)
		}
		if hdr.Typeflag == tar.TypeDir {
			if err := os.MkdirAll(dest, 0o755); err != nil {
				return err
			}
			continue
		}
		if hdr.Typeflag == tar.TypeSymlink {
			if rootedLink(hdr.Linkname) {
				return fmt.Errorf("absolute symlink target not allowed: %s", hdr.Linkname)
			}
			targetPath := filepath.Join(filepath.Dir(dest), hdr.Linkname)
			cleanDestDir := filepath.Clean(destDir)
			cleanTarget := filepath.Clean(targetPath)
			if cleanTarget != cleanDestDir && !strings.HasPrefix(cleanTarget, cleanDestDir+string(filepath.Separator)) {
				return fmt.Errorf("illegal symlink target outside destination: %s", hdr.Linkname)
			}

			if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
				return err
			}
			if err := os.Remove(dest); err != nil && !os.IsNotExist(err) {
				return err
			}
			if err := os.Symlink(hdr.Linkname, dest); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		f, err := os.Create(dest)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(f, tr)
		f.Close()
		if copyErr != nil {
			return copyErr
		}
	}

	// The tar reader stops at the end-of-archive marker, before the padding
	// git writes after it, which git cannot finish writing unless it is read.
	if _, err := io.Copy(io.Discard, stdout); err != nil {
		return fmt.Errorf("read archive: %w", err)
	}
	completed = true
	return <-done
}

// rootedLink reports whether a symlink target starts at the root of a drive
// or file system rather than at the link's directory: it starts with a slash
// or backslash, which a share (\\host\share or //host/share) does too, or
// with a drive letter and a colon (C:\, C:). The test is the same on every
// system, though only Windows reads a backslash or a drive this way: Windows
// counts neither "/etc/passwd" nor "C:etc" as absolute, yet a link to either
// leaves the directory it is extracted to.
func rootedLink(target string) bool {
	if strings.HasPrefix(target, "/") || strings.HasPrefix(target, `\`) {
		return true
	}
	return len(target) >= 2 && target[1] == ':' &&
		('a' <= target[0] && target[0] <= 'z' || 'A' <= target[0] && target[0] <= 'Z')
}
