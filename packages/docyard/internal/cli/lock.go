package cli

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/docyard-project/docyard/packages/docyard/internal/deps"
	"github.com/docyard-project/docyard/packages/docyard/internal/lock"
	"github.com/docyard-project/docyard/packages/docyard/internal/version"
)

// docyard lock and docyard update write the lock also when CI is set: they
// are how a locked build gets a current lock. They refuse --locked, which
// says never to write it.

func newLockCmd(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "lock",
		Short: "Write the entries docyard.lock is missing and move the stale ones; current entries stay",
		Long: `Writes docyard.lock beside the configuration file (or where --lock or
DOCYARD_LOCK says): the entries it is missing, the stale ones moved to what
docyard.toml names now, and the Docyard version when it names none. Entries the
project no longer uses are removed. Current entries stay as they are. On a
family member, the Docyard version is a copy of the one in the root's
docyard.lock at the locked commit, and lock refreshes a copy that differs.
Commit the file: builds in CI or with --locked fail without it.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			project, err := opts.project()
			if err != nil {
				return err
			}
			do, err := opts.depsOptions(cmd, deps.Write)
			if err != nil {
				return err
			}
			res, err := deps.Lock(project, do)
			if err != nil {
				return err
			}
			noteUnversioned(cmd.ErrOrStderr(), res)
			return nil
		},
	}
}

func newUpdateCmd(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "update [name...]",
		Short: "Move the named entries of docyard.lock (docyard, family, design, api:<name>), or all of them, to what docyard.toml names now",
		Long: `Moves the named entries of docyard.lock to what docyard.toml names now.
The name docyard moves the Docyard version the lock names to this Docyard's,
forward or back. Without names, every entry moves, and the Docyard version
moves only forward. On a family member, the Docyard version follows the
root: family moves the root's commit and takes the version in the root's
docyard.lock there, forward or back, and docyard is refused.`,
		RunE: func(cmd *cobra.Command, names []string) error {
			project, err := opts.project()
			if err != nil {
				return err
			}
			do, err := opts.depsOptions(cmd, deps.Write)
			if err != nil {
				return err
			}
			res, err := deps.Update(project, names, do)
			if err != nil {
				return err
			}
			noteUnversioned(cmd.ErrOrStderr(), res)
			return nil
		},
	}
}

// noteUnversioned says, after a development build wrote a lock that names
// no Docyard version, that a locked release build will refuse it.
// A member's lock copies its root's version, whatever build wrote it,
// so on a member the note names the root.
func noteUnversioned(log io.Writer, res *deps.Result) {
	if res.Wrote && res.Lock.Docyard == "" && res.Lock.DocyardFollows == "family" {
		fmt.Fprintln(log, "docyard: the family root's docyard.lock names no Docyard version, so neither does docyard.lock; "+
			"CI fails until you run docyard update docyard in the root, push it, and run docyard update family")
		return
	}
	if res.Wrote && res.Lock.Docyard == "" && !lock.IsRelease(version.Version) {
		fmt.Fprintln(log, "docyard: this is a development build, so docyard.lock names no Docyard version; "+
			"CI fails until a release runs docyard update docyard")
	}
}
