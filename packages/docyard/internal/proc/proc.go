// Package proc runs external programs: the tools the extractors depend on
// (griffe, cargo, node, uv, git) under a bounded deadline, and the site's
// build steps and servers (bun, nuxt, node, wrangler) without one.
//
// Every extraction backend shells out to a build tool that can block
// indefinitely: cargo resolving a registry, uv fetching build dependencies,
// griffe importing a package that opens a socket. Without a deadline a stuck
// child hangs the docs build with no output and no way to recover short of
// killing CI, so all subprocess construction goes through this package.
//
// On Linux and macOS, the processes a command starts end with it, and a signal
// that stops docyard stops them first (see Cmd.Run).
package proc

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"time"
)

// DefaultTimeout bounds a single external tool invocation. Generous enough for
// a cold `cargo rustdoc` or `uv build` on a large project, short enough that a
// wedged child fails the build instead of hanging it.
const DefaultTimeout = 15 * time.Minute

// TimeoutEnv overrides DefaultTimeout, in seconds. Extraction time scales with
// the size of the crate or package being documented, so the ceiling has to be
// tunable without a rebuild.
const TimeoutEnv = "DOCYARD_SUBPROCESS_TIMEOUT"

// Timeout returns the configured subprocess deadline. An unset, malformed, or
// non-positive TimeoutEnv falls back to DefaultTimeout.
func Timeout() time.Duration {
	if v := os.Getenv(TimeoutEnv); v != "" {
		if secs, err := strconv.Atoi(v); err == nil && secs > 0 {
			return time.Duration(secs) * time.Second
		}
		fmt.Fprintf(os.Stderr, "docyard: ignoring invalid %s=%q\n", TimeoutEnv, v)
	}
	return DefaultTimeout
}

// Cmd is a deadline-bound external command. Build one with Command, configure
// its streams like any exec.Cmd through the embedded field, then Run it.
type Cmd struct {
	*exec.Cmd

	ctx     context.Context
	cancel  context.CancelFunc
	timeout time.Duration
}

// Command builds a deadline-bound command. Close releases its resources; Run
// closes it for you.
func Command(name string, args ...string) *Cmd {
	timeout := Timeout()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	return build(ctx, cancel, timeout, name, args)
}

// Untimed builds a command without a deadline, for a server that runs until it
// is stopped or a step whose length depends on the site, such as its build.
func Untimed(name string, args ...string) *Cmd {
	ctx, cancel := context.WithCancel(context.Background())
	return build(ctx, cancel, 0, name, args)
}

func build(ctx context.Context, cancel context.CancelFunc, timeout time.Duration, name string, args []string) *Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	// A deadline stops every process the child started, not only the child.
	cmd.Cancel = func() error { return kill(cmd.Process) }
	// Give a killed child a moment to flush diagnostics before its pipes close.
	cmd.WaitDelay = 5 * time.Second
	return &Cmd{Cmd: cmd, ctx: ctx, cancel: cancel, timeout: timeout}
}

// Close releases the deadline timer. Safe to call more than once.
func (c *Cmd) Close() { c.cancel() }

// Run executes the command, reporting a deadline kill as a timeout rather than
// as an opaque "signal: killed". label names the tool for the error message
// (e.g. "python extractor").
//
// The processes the command starts end with it. When it exits, Run stops
// those it left running. When docyard is told to stop (SIGINT, SIGTERM, or
// SIGHUP) while the command runs, Run passes the signal on to all of them,
// waits until they are gone, and then lets the signal stop docyard.
func (c *Cmd) Run(label string) error {
	defer c.Close()
	err := run(c.Cmd)
	if c.ctx.Err() == context.DeadlineExceeded {
		return fmt.Errorf("%s: timed out after %s (set %s, in seconds, to allow longer)",
			label, c.timeout, TimeoutEnv)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", label, err)
	}
	return nil
}
