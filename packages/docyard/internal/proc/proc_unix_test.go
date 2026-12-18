//go:build linux || darwin

package proc_test

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/docyard-project/docyard/packages/docyard/internal/proc"
)

// server waits for the listening helper to record itself in file, makes sure
// the test kills it in the end whatever happens, and returns its address.
func server(t *testing.T, file string) string {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if record, err := os.ReadFile(file); err == nil {
			var pid int
			var addr string
			if _, err := fmt.Sscanf(string(record), "%d %s", &pid, &addr); err != nil {
				t.Fatalf("read %s: %v", file, err)
			}
			t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })
			return addr
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("the server did not start")
	return ""
}

// stops reports whether the server at addr stops accepting connections
// within a few seconds.
func stops(addr string) bool {
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", addr, time.Second)
		if err != nil {
			return true
		}
		conn.Close()
		time.Sleep(50 * time.Millisecond)
	}
	return false
}

// A signal that stops docyard (kill, or Ctrl-C) stops the server its child
// started as well, and docyard then ends by that signal.
func TestSignalStopsGrandchildren(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGTERM, syscall.SIGINT} {
		t.Run(sig.String(), func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "addr")
			supervisor := exec.Command(os.Args[0])
			supervisor.Env = append(os.Environ(), helperEnv+"=supervise", addrEnv+"="+file)
			if err := supervisor.Start(); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = supervisor.Process.Kill() })
			addr := server(t, file)

			if err := supervisor.Process.Signal(sig); err != nil {
				t.Fatal(err)
			}
			if !stops(addr) {
				t.Errorf("the server at %s still runs after %s stopped its supervisor", addr, sig)
			}
			_ = supervisor.Wait()
			status, ok := supervisor.ProcessState.Sys().(syscall.WaitStatus)
			if !ok || !status.Signaled() || status.Signal() != sig {
				t.Errorf("supervisor ended with %v, want to be stopped by %s", supervisor.ProcessState, sig)
			}
		})
	}
}

// A child that exits leaves no process it started behind.
func TestRunStopsLeftoverGrandchildren(t *testing.T) {
	file := filepath.Join(t.TempDir(), "addr")
	cmd := proc.Untimed(os.Args[0])
	cmd.Env = append(os.Environ(), helperEnv+"=spawn-exit", addrEnv+"="+file)
	if err := cmd.Run("spawner"); err != nil {
		t.Fatalf("Run: %v", err)
	}
	addr := server(t, file)
	if !stops(addr) {
		t.Errorf("the server at %s still runs after the child that started it exited", addr)
	}
}
