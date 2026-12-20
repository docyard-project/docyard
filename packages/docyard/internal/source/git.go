package source

import (
	"bytes"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/proc"
	"github.com/docyard-project/docyard/packages/docyard/internal/tools"
)

var (
	fullCommit  = regexp.MustCompile(`^[0-9a-f]{40}$`)
	shortCommit = regexp.MustCompile(`^[0-9a-f]{4,39}$`)
)

// git runs git in dir and returns its trimmed output. A failure carries what
// git wrote to stderr. Git never asks for credentials on the terminal, and
// ssh runs in batch mode unless the user chose how git runs ssh (in the
// environment or with core.sshCommand), so a private repository fails instead
// of waiting for input. The command is quick whatever the size of the
// repository, so it has proc's deadline.
func git(dir string, args ...string) (string, error) {
	return gitWith(proc.Command, dir, nil, args...)
}

// gitTransfer runs git as git does, for a command that downloads a tree.
// It takes as long as the tree is large, so it has no deadline,
// as the fetch and push of a Pages deploy have none.
//
// It is a variable so that a test can make the transfer fail in ways git does not.
var gitTransfer = func(dir string, args ...string) (string, error) {
	return gitWith(proc.Untimed, dir, nil, args...)
}

// gitWith runs git as git does, built by command, with env added to its
// environment.
func gitWith(command func(string, ...string) *proc.Cmd, dir string, env []string, args ...string) (string, error) {
	cmd := command(tools.Path("git"), args...)
	cmd.Dir = dir
	cmd.Env = append(append(os.Environ(), "GIT_TERMINAL_PROMPT=0"), env...)
	if !userChoosesSSH(dir) {
		cmd.Env = append(cmd.Env, "GIT_SSH_COMMAND=ssh -o BatchMode=yes")
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run("git " + subcommand(args)); err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return "", fmt.Errorf("%w: %s", err, msg)
		}
		return "", err
	}
	return strings.TrimSpace(stdout.String()), nil
}

// subcommand is the git command args run, after any -c options.
func subcommand(args []string) string {
	for len(args) > 2 && args[0] == "-c" {
		args = args[2:]
	}
	return args[0]
}

// userChoosesSSH reports whether the environment or git's configuration for
// dir names the ssh command git runs.
func userChoosesSSH(dir string) bool {
	if os.Getenv("GIT_SSH_COMMAND") != "" || os.Getenv("GIT_SSH") != "" {
		return true
	}
	cmd := proc.Command(tools.Path("git"), "config", "--get", "core.sshCommand")
	cmd.Dir = dir
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	// Git exits with 1 when the key is not set.
	return cmd.Run("git config") == nil && strings.TrimSpace(stdout.String()) != ""
}

// remoteRefs lists the tags and branches of the repository at url. An
// annotated tag is listed with the commit it points at.
func remoteRefs(url string) ([]Ref, error) {
	out, err := git("", "ls-remote", "--tags", "--heads", "--end-of-options", url)
	if err != nil {
		return nil, fmt.Errorf("git+%s: %w", url, err)
	}
	return parseRefs(out, "\t", func(f []string) (string, string, string) {
		return f[1], f[0], ""
	})
}

// localRefs lists the tags and local branches of the repository holding dir.
func localRefs(dir string) ([]Ref, error) {
	out, err := git(dir, "for-each-ref", "--format=%(refname) %(objectname) %(*objectname)", "refs/tags", "refs/heads")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", dir, err)
	}
	return parseRefs(out, " ", func(f []string) (string, string, string) {
		peeled := ""
		if len(f) > 2 {
			peeled = f[2]
		}
		return f[0], f[1], peeled
	})
}

// parseRefs reads lines of a ref name and an object, where the object of a
// "^{}" line, or the peeled object fields gives, replaces that of an
// annotated tag.
func parseRefs(out, sep string, fields func([]string) (name, object, peeled string)) ([]Ref, error) {
	var refs []Ref
	index := map[string]int{}
	for _, line := range strings.Split(out, "\n") {
		f := strings.Split(strings.TrimSpace(line), sep)
		if len(f) < 2 {
			continue
		}
		name, object, peeled := fields(f)
		if peeled != "" {
			object = peeled
		}
		if base, ok := strings.CutSuffix(name, "^{}"); ok {
			if i, ok := index[base]; ok {
				refs[i].Commit = object
			}
			continue
		}
		var ref Ref
		if tag, ok := strings.CutPrefix(name, "refs/tags/"); ok {
			ref = Ref{Name: tag, Commit: object}
		} else if branch, ok := strings.CutPrefix(name, "refs/heads/"); ok {
			ref = Ref{Name: branch, Commit: object, Branch: true}
		} else {
			continue
		}
		index[name] = len(refs)
		refs = append(refs, ref)
	}
	return refs, nil
}

// ResolveGit finds the commit s names now and the ref that names it:
// "refs/heads/<default branch>" without a version, "refs/tags/<tag>" or
// "refs/heads/<branch>" for a name, and "" for a full commit, which it
// returns without contacting the repository.
func ResolveGit(s Spec) (commit, ref string, err error) {
	if s.Kind != KindGit {
		return "", "", fmt.Errorf("%s is not a git source", s)
	}
	if s.Version == "" {
		return defaultBranch(s)
	}
	return resolveRemote(s, s.Version)
}

// defaultBranch finds the branch the repository's HEAD names, and its commit.
func defaultBranch(s Spec) (commit, ref string, err error) {
	out, err := git("", "ls-remote", "--symref", "--end-of-options", s.URL, "HEAD")
	if err != nil {
		return "", "", fmt.Errorf("%s: %w", at(s), err)
	}
	// "ref: refs/heads/main\tHEAD", then "<commit>\tHEAD".
	for _, line := range strings.Split(out, "\n") {
		object, name, ok := strings.Cut(strings.TrimSpace(line), "\t")
		if !ok || name != "HEAD" {
			continue
		}
		if target, ok := strings.CutPrefix(object, "ref: "); ok {
			ref = target
		} else if fullCommit.MatchString(object) {
			commit = object
		}
	}
	if !strings.HasPrefix(ref, "refs/heads/") || commit == "" {
		return "", "", fmt.Errorf("%s: the repository has no default branch; name a tag, branch, or commit after @", at(s))
	}
	return commit, ref, nil
}

// resolveRemote finds the commit version names in the repository at url,
// and the ref that names it: a full commit as is with no ref, otherwise a
// tag ("refs/tags/<version>"), then a branch ("refs/heads/<version>").
func resolveRemote(s Spec, version string) (commit, ref string, err error) {
	if fullCommit.MatchString(version) {
		return version, "", nil
	}
	refs, err := remoteRefs(s.URL)
	if err != nil {
		return "", "", err
	}
	for _, branch := range []bool{false, true} {
		for _, r := range refs {
			if r.Name == version && r.Branch == branch {
				if branch {
					return r.Commit, "refs/heads/" + version, nil
				}
				return r.Commit, "refs/tags/" + version, nil
			}
		}
	}
	if shortCommit.MatchString(version) {
		return "", "", fmt.Errorf("%s: the repository has no tag or branch %q; a commit is written with all 40 hex digits", label(s, version), version)
	}
	return "", "", fmt.Errorf("%s: the repository has no tag or branch %q", label(s, version), version)
}

// gitBase is the directory in cacheDir that holds the trees fetched from the
// repository at url, one directory per commit.
func gitBase(cacheDir, url string) string { return filepath.Join(cacheDir, "git", shortHash(url)) }

// tagRecord is the file, beside the cached trees of a repository in base,
// that records the commit a tag named when it was fetched.
func tagRecord(base, tag string) string { return filepath.Join(base, "tags", shortHash(tag)) }

// readTagRecord returns the commit recorded for tag, if there is a record
// that names a full commit.
func readTagRecord(base, tag string) (string, bool) {
	b, err := os.ReadFile(tagRecord(base, tag))
	if err != nil {
		return "", false
	}
	commit, name, _ := strings.Cut(strings.TrimSuffix(string(b), "\n"), "\n")
	if name != tag || !fullCommit.MatchString(commit) {
		return "", false
	}
	return commit, true
}

// writeTagRecord records the commit of tag. A record that cannot be written
// only means the tag is looked up again next time.
func writeTagRecord(base, tag, commit string) {
	dir := filepath.Dir(tagRecord(base, tag))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	f, err := os.CreateTemp(dir, ".record-*")
	if err != nil {
		return
	}
	_, err = f.WriteString(commit + "\n" + tag + "\n")
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(f.Name(), tagRecord(base, tag))
	}
	if err != nil {
		os.Remove(f.Name())
	}
}

// fetchGit writes out the tree of the commit version names, fetched with
// depth 1. A commit is fetched once. A tag is looked up once and its commit
// recorded, so a pinned tag whose tree is cached builds without the
// repository; a branch is looked up on every call.
func fetchGit(s Spec, version, cacheDir string) (Fetched, error) {
	base := gitBase(cacheDir, s.URL)
	commit, ok := readTagRecord(base, version)
	tag := false
	if !ok || !dirExists(filepath.Join(base, commit)) {
		var ref string
		var err error
		if commit, ref, err = resolveRemote(s, version); err != nil {
			return Fetched{}, err
		}
		tag = strings.HasPrefix(ref, "refs/tags/")
	}
	dir := filepath.Join(base, commit)
	err := cached(dir, func(tmp string) error {
		return withWorkDir(filepath.Dir(dir), func(work string) error {
			// No template: one the user names could give the repository
			// an info/attributes file, which git archive reads.
			if _, err := git(work, "init", "-q", "--bare", "--template="); err != nil {
				return err
			}
			// The fetch has no deadline, so it can outlast staleAge;
			// fresh directories are not another run's leftovers.
			stop := keepFresh(work, tmp)
			defer stop()
			_, err := gitTransfer(work, "fetch", "-q", "--depth", "1", "--no-tags", "--end-of-options", s.URL, commit)
			if err != nil {
				return fmt.Errorf("%s: fetch %s: %w", label(s, version), commit, err)
			}
			if err := archiveTree(work, commit, work, tmp); err != nil {
				return fmt.Errorf("%s: %w", label(s, version), err)
			}
			return nil
		})
	})
	if err != nil {
		return Fetched{}, err
	}
	if tag {
		writeTagRecord(base, version, commit)
	}
	return Fetched{Root: dir, Path: subPath(dir, s.Sub), Rev: commit, Top: dir}, nil
}

// CachedGit returns the tree of commit when the cache holds it, and never
// contacts the repository. The tree is the one fetchGit wrote, and Path is
// the spec's #path in it, which the caller checks. A commit that is not 40
// hex digits is never cached.
func CachedGit(s Spec, commit, cacheDir string) (Fetched, bool) {
	if s.Kind != KindGit || !fullCommit.MatchString(commit) {
		return Fetched{}, false
	}
	dir := filepath.Join(gitBase(cacheDir, s.URL), commit)
	if !dirExists(dir) {
		return Fetched{}, false
	}
	return Fetched{Root: dir, Path: subPath(dir, s.Sub), Rev: commit, Top: dir}, true
}

// fetchLocal writes out the tree of the repository holding repo at version.
// Root is repo's place in that tree, and Path the spec's path resolved
// against it, which must stay inside the repository.
func fetchLocal(s Spec, version, repo, cacheDir string) (Fetched, error) {
	top, err := git(repo, "rev-parse", "--show-toplevel")
	if err != nil {
		return Fetched{}, fmt.Errorf("%s at %s: the project is not in a git repository: %w", s.Path, version, err)
	}
	prefix, err := git(repo, "rev-parse", "--show-prefix")
	if err != nil {
		return Fetched{}, err
	}
	commit, err := git(repo, "rev-parse", "--verify", "--quiet", "--end-of-options", version+"^{commit}")
	if err != nil || commit == "" {
		return Fetched{}, fmt.Errorf("%s at %s: the repository has no tag, branch, or commit %q", s.Path, version, version)
	}
	rel := path.Join(prefix, filepath.ToSlash(s.Path))
	if filepath.IsAbs(s.Path) {
		r, err := filepath.Rel(top, s.Path)
		if err != nil {
			return Fetched{}, err
		}
		rel = filepath.ToSlash(r)
	}
	rel = path.Clean(rel)
	if rel == ".." || strings.HasPrefix(rel, "../") {
		return Fetched{}, fmt.Errorf("%s at %s: the path is outside the git repository %s", s.Path, version, top)
	}
	dir := filepath.Join(cacheDir, "path", shortHash(top), commit)
	err = cached(dir, func(tmp string) error {
		return withWorkDir(filepath.Dir(dir), func(work string) error {
			if err := archiveTree(top, commit, work, tmp); err != nil {
				return fmt.Errorf("%s at %s: %w", s.Path, version, err)
			}
			return nil
		})
	})
	if err != nil {
		return Fetched{}, err
	}
	f := Fetched{Root: filepath.Join(dir, filepath.FromSlash(prefix)), Path: filepath.Join(dir, filepath.FromSlash(rel)), Rev: commit, Top: dir}
	if _, err := os.Stat(f.Path); err != nil {
		return Fetched{}, fmt.Errorf("%s at %s: the repository's tree at %s does not contain %s", s.Path, version, commit, rel)
	}
	return f, nil
}

func dirExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}

// withWorkDir runs fn on a new temporary directory in parent, removed after.
func withWorkDir(parent string, fn func(work string) error) error {
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	work, err := os.MkdirTemp(parent, ".tmp-work-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	return fn(work)
}

// archiveTree writes the tree of commit in the repository at repo into dir,
// through git archive and the same checks as any downloaded archive. The
// tar file is written in scratch.
func archiveTree(repo, commit, scratch, dir string) error {
	tarFile := filepath.Join(scratch, "tree.tar")
	// The user's and the system's attributes files, and their line-ending
	// settings, could drop or rewrite files in the archive; the tree's own
	// .gitattributes still apply, with LF line endings.
	if _, err := gitWith(proc.Command, repo, []string{"GIT_ATTR_NOSYSTEM=1"},
		"-c", "core.attributesFile=/dev/null", "-c", "core.autocrlf=false", "-c", "core.eol=lf",
		"archive", "--format=tar", "-o", tarFile, "--end-of-options", commit); err != nil {
		return err
	}
	defer os.Remove(tarFile)
	f, err := os.Open(tarFile)
	if err != nil {
		return err
	}
	defer f.Close()
	return extractTar(f, dir, false)
}

// subPath is the #path of a spec inside root, or root itself.
func subPath(root, sub string) string {
	if sub == "" {
		return root
	}
	return filepath.Join(root, filepath.FromSlash(sub))
}
