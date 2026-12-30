//go:build linux || darwin

package proc_test

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"os/signal"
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
// within the given time.
func stops(addr string, within time.Duration) bool {
	deadline := time.Now().Add(within)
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

// supervise starts the helper that stands in for the docyard command, running
// the server helper child, in a process group of its own, as a shell starts a
// job. It returns the helper and the server's address.
func supervise(t *testing.T, child string) (*exec.Cmd, string) {
	t.Helper()
	return start(t, "supervise", child)
}

// start starts the helper mode, running the server helper child, as
// supervise does.
func start(t *testing.T, mode, child string) (*exec.Cmd, string) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "addr")
	docyard := exec.Command(os.Args[0])
	docyard.Env = append(os.Environ(), helperEnv+"="+mode, childEnv+"="+child, addrEnv+"="+file)
	docyard.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := docyard.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = docyard.Process.Kill(); _ = docyard.Wait() })
	return docyard, server(t, file)
}

// endedBy checks that the docyard helper ended by sig, as a shell reports
// with the exit status 128+sig.
func endedBy(t *testing.T, docyard *exec.Cmd, sig syscall.Signal) {
	t.Helper()
	_ = docyard.Wait()
	status, ok := docyard.ProcessState.Sys().(syscall.WaitStatus)
	if !ok || !status.Signaled() || status.Signal() != sig {
		t.Errorf("docyard ended with %v, want to be stopped by %s", docyard.ProcessState, sig)
	}
}

// `kill <docyard>` reaches only docyard. It passes SIGTERM on to the server,
// kills a server that ignores it after a grace period, and then ends by
// SIGTERM itself.
func TestTermToDocyardStopsTheServer(t *testing.T) {
	for _, child := range []string{"listen", "listen-stubborn"} {
		t.Run(child, func(t *testing.T) {
			docyard, addr := supervise(t, child)
			if err := docyard.Process.Signal(syscall.SIGTERM); err != nil {
				t.Fatal(err)
			}
			if !stops(addr, 10*time.Second) {
				t.Errorf("the server at %s still runs after docyard got SIGTERM", addr)
			}
			endedBy(t, docyard, syscall.SIGTERM)
		})
	}
}

// Ctrl-C reaches the whole foreground group. docyard waits for the server
// to stop and then ends by SIGINT, which a shell reports as status 130.
func TestInterruptToTheGroupEndsDocyardBySIGINT(t *testing.T) {
	if signal.Ignored(syscall.SIGINT) {
		t.Skip("SIGINT is ignored in this process and in the processes it starts")
	}
	docyard, addr := supervise(t, "listen")
	if err := syscall.Kill(-docyard.Process.Pid, syscall.SIGINT); err != nil {
		t.Fatal(err)
	}
	if !stops(addr, 5*time.Second) {
		t.Errorf("the server at %s still runs after Ctrl-C", addr)
	}
	endedBy(t, docyard, syscall.SIGINT)
}

// A program stopped by Ctrl-C can end before docyard has looked at the same
// signal. docyard still ends by it.
func TestSignalAsTheProgramEndsStillEndsDocyard(t *testing.T) {
	if signal.Ignored(syscall.SIGINT) {
		t.Skip("SIGINT is ignored in this process and in the processes it starts")
	}
	// The order of the two is up to the scheduler, so try often.
	for i := 0; i < 20 && !t.Failed(); i++ {
		docyard := exec.Command(os.Args[0])
		docyard.Env = append(os.Environ(), helperEnv+"=supervise", childEnv+"=interrupt-parent")
		if err := docyard.Start(); err != nil {
			t.Fatal(err)
		}
		endedBy(t, docyard, syscall.SIGINT)
	}
}

// A supervisor that kills docyard's whole process group (`timeout -s KILL`,
// `kill -9 -<pgid>`) kills the server with it: it stays in docyard's group.
func TestKillOfTheGroupStopsTheServer(t *testing.T) {
	docyard, addr := supervise(t, "listen")
	if err := syscall.Kill(-docyard.Process.Pid, syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	if !stops(addr, 5*time.Second) {
		t.Errorf("the server at %s still runs after its process group was killed", addr)
	}
}

// A process the command leaves running on purpose, as a hook's `mock-api &`
// does, keeps running after the command exits.
func TestRunLeavesBackgroundProcessesRunning(t *testing.T) {
	file := filepath.Join(t.TempDir(), "addr")
	cmd := proc.Untimed(os.Args[0])
	cmd.Env = append(os.Environ(), helperEnv+"=spawn-exit", addrEnv+"="+file)
	if err := cmd.Run("hook"); err != nil {
		t.Fatalf("Run: %v", err)
	}
	addr := server(t, file)
	if stops(addr, time.Second) {
		t.Errorf("the background server at %s stopped when the command that started it exited", addr)
	}
}

// A library host that ran the command line once (docyard_run) keeps its own
// signal handling afterwards: SIGTERM ends it as it would without docyard,
// and is not passed on to the program docyard runs for it.
func TestUnsuperviseLeavesSignalsToTheHost(t *testing.T) {
	host, addr := start(t, "unsupervise", "listen")
	if err := host.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	endedBy(t, host, syscall.SIGTERM)
	if stops(addr, 2*time.Second) {
		t.Errorf("the server at %s stopped: docyard passed the host's SIGTERM on", addr)
	}
}
