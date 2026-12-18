// Package deploy publishes built sites.
package deploy

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/fsutil"
	"github.com/docyard-project/docyard/packages/docyard/internal/proc"
	"github.com/docyard-project/docyard/packages/docyard/internal/tools"
)

// marker tells GitHub Pages to serve the files as they are, without Jekyll,
// which would drop folders such as _nuxt/. Its presence also records that a
// branch holds a published site.
const marker = ".nojekyll"

// attempts bounds the retries when another project pushes to the same branch.
const attempts = 3

// Pages publishes a built site to a branch of a git repository.
type Pages struct {
	Repository string // "owner/name" on GitHub, a git URL, or a local path
	Branch     string
	Path       string   // directory of the branch to publish into; empty for all of it
	Keep       []string // paths within it that other projects publish
	Source     string   // the built site
	Message    string
	Force      bool // replace a branch that holds no published site
	Log        io.Writer
}

var githubName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9._-]+$`)

// remoteURL expands "owner/name" to GitHub's SSH address, which a deploy key
// can use.
func remoteURL(repository string) string {
	if githubName.MatchString(repository) {
		return "git@github.com:" + repository + ".git"
	}
	return repository
}

// Publish replaces the published files with the source directory's, commits,
// and pushes. Only an actual change is committed.
func (p Pages) Publish() error {
	if entries, err := os.ReadDir(p.Source); err != nil || len(entries) == 0 {
		return fmt.Errorf("%s holds no site; build it first", p.Source)
	}
	var pushErr error
	for range attempts {
		pushed, err := p.attempt()
		if err != nil || pushed == nil {
			return err
		}
		pushErr = pushed.err
		if pushErr == nil {
			return nil
		}
	}
	return fmt.Errorf("push to %s failed %d times: %w", p.Repository, attempts, pushErr)
}

type pushResult struct{ err error }

// attempt makes the commit on top of what is published now, so a retry never
// overwrites a commit another project made in the meantime, and pushes it.
// A nil result without an error means there was nothing to publish.
func (p Pages) attempt() (*pushResult, error) {
	work, err := os.MkdirTemp("", "docyard-publish-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(work)

	if err := p.git(work, "init", "--quiet"); err != nil {
		return nil, err
	}
	if err := p.git(work, "remote", "add", "origin", remoteURL(p.Repository)); err != nil {
		return nil, err
	}
	if err := p.checkout(work); err != nil {
		return nil, err
	}
	if err := p.apply(work); err != nil {
		return nil, err
	}
	// Forced, so ignore rules cannot leave built files out.
	if err := p.git(work, "add", "--all", "--force"); err != nil {
		return nil, err
	}
	if proc.Command(tools.Path("git"), "-C", work, "diff", "--cached", "--quiet").Run("git diff") == nil {
		fmt.Fprintln(p.Log, "docyard: the published site is already up to date")
		return nil, nil
	}
	if err := p.commit(work); err != nil {
		return nil, err
	}
	err = p.transfer(work, "push", "--quiet", "origin", "HEAD:refs/heads/"+p.Branch)
	if err == nil {
		fmt.Fprintf(p.Log, "docyard: published to %s, branch %s\n", p.Repository, p.Branch)
	}
	return &pushResult{err}, nil
}

// checkout puts the work tree at the remote branch, if it exists.
func (p Pages) checkout(work string) error {
	list, err := p.output(work, "ls-remote", "--heads", "origin", "refs/heads/"+p.Branch)
	if err != nil {
		return fmt.Errorf("reach %s: %w", p.Repository, err)
	}
	if strings.TrimSpace(list) == "" {
		return nil // a new branch starts from the empty repository
	}
	if err := p.transfer(work, "fetch", "--quiet", "--depth", "1", "origin", p.Branch); err != nil {
		return err
	}
	if err := p.git(work, "checkout", "--quiet", "--force", "--detach", "FETCH_HEAD"); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(work, marker)); err != nil && !p.Force {
		return fmt.Errorf("branch %s of %s has files but no %s, so it does not look like a published site; publishing replaces its contents (use --force if that is intended)", p.Branch, p.Repository, marker)
	}
	return nil
}

// apply replaces the published files in the work tree with the source's.
func (p Pages) apply(work string) error {
	target := filepath.Join(work, filepath.FromSlash(p.Path))
	keep := make([]string, len(p.Keep))
	for i, k := range p.Keep {
		keep[i] = path.Clean(k)
	}
	if p.Path == "" {
		keep = append(keep, ".git", marker)
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return err
	}
	if err := clear(target, "", keep); err != nil {
		return err
	}
	err := filepath.WalkDir(p.Source, func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(p.Source, file)
		if err != nil {
			return err
		}
		if rel != "." && slices.Contains(keep, filepath.ToSlash(rel)) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(target, rel), 0o755)
		}
		return fsutil.CopyFile(file, filepath.Join(target, rel))
	})
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(work, marker), nil, 0o644)
}

// clear removes everything under dir except the kept paths (slash-separated,
// relative to the top call) and the directories leading to them.
func clear(dir, rel string, keep []string) error {
	entries, err := os.ReadDir(filepath.Join(dir, rel))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, entry := range entries {
		child := path.Join(filepath.ToSlash(rel), entry.Name())
		if child == ".git" || slices.Contains(keep, child) {
			continue
		}
		leads := slices.ContainsFunc(keep, func(k string) bool { return strings.HasPrefix(k, child+"/") })
		if leads && entry.IsDir() {
			if err := clear(dir, child, keep); err != nil {
				return err
			}
			continue
		}
		if err := os.RemoveAll(filepath.Join(dir, filepath.FromSlash(child))); err != nil {
			return err
		}
	}
	return nil
}

func (p Pages) commit(work string) error {
	args := []string{}
	// A CI runner often has no identity configured.
	if _, err := p.output(work, "config", "user.name"); err != nil && os.Getenv("GIT_AUTHOR_NAME") == "" {
		args = append(args, "-c", "user.name=docyard", "-c", "user.email=docyard@users.noreply.github.com")
	}
	return p.git(work, append(args, "commit", "--quiet", "--no-verify", "-m", p.Message)...)
}

// git runs a git command that is quick whatever the size of the site,
// under proc's deadline.
func (p Pages) git(dir string, args ...string) error {
	return p.run(proc.Command(tools.Path("git"), args...), dir, args[0])
}

// transfer runs a git command that moves the published files to or from the
// remote. It takes as long as the site is large, so it has no deadline, as
// the upload to Cloudflare has none; Publish retries a push that fails.
func (p Pages) transfer(dir string, args ...string) error {
	return p.run(proc.Untimed(tools.Path("git"), args...), dir, args[0])
}

func (p Pages) run(cmd *proc.Cmd, dir, command string) error {
	cmd.Dir = dir
	cmd.Stdout, cmd.Stderr = p.Log, p.Log
	return cmd.Run("git " + command)
}

func (p Pages) output(dir string, args ...string) (string, error) {
	cmd := proc.Command(tools.Path("git"), args...)
	cmd.Dir = dir
	cmd.Stderr = p.Log
	out, err := cmd.Output("git " + args[0])
	return string(out), err
}
