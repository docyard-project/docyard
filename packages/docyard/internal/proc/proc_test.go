package proc_test

import (
	"fmt"
	"go/token"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/docyard-project/docyard/packages/docyard/internal/proc"
)

// helperEnv makes this test binary re-execute itself as the child process, so
// the tests need no external commands. Depending on `true`, `false` and
// `sleep` would fail outright on Windows, which matters here: the project
// cross-builds and publishes a Windows binary, so `go test ./...` has to pass
// there too.
const helperEnv = "DOCYARD_PROC_TEST_HELPER"

func TestMain(m *testing.M) {
	switch os.Getenv(helperEnv) {
	case "exit0":
		os.Exit(0)
	case "exit1":
		os.Exit(1)
	case "print":
		fmt.Print("printed")
		os.Exit(0)
	case "print-both":
		fmt.Print("printed")
		fmt.Fprint(os.Stderr, " and warned")
		os.Exit(0)
	case "hang":
		// Far longer than any deadline under test: the point is that the
		// parent kills it, not that it finishes.
		time.Sleep(10 * time.Minute)
		os.Exit(0)
	case "supervise":
		// Stands in for the docyard command: runs a server (the helper
		// named by childEnv) until a signal stops it.
		proc.Supervise()
		cmd := proc.Untimed(os.Args[0])
		cmd.Env = append(os.Environ(), helperEnv+"="+os.Getenv(childEnv))
		if err := cmd.Run("server"); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	case "unsupervise":
		// Stands in for a program that loads docyard as a library and ran
		// the command line in it before: runs a server (the helper named
		// by childEnv) with signals left to itself.
		proc.Supervise()
		proc.Unsupervise()
		cmd := proc.Untimed(os.Args[0])
		cmd.Env = append(os.Environ(), helperEnv+"="+os.Getenv(childEnv))
		if err := cmd.Run("server"); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	case "spawn-exit":
		// Stands in for a hook that starts a server in the background
		// (`mock-api &`): starts the process that listens, then exits.
		server := exec.Command(os.Args[0])
		server.Env = append(os.Environ(), helperEnv+"=listen")
		if err := server.Start(); err != nil {
			os.Exit(1)
		}
		for range 200 {
			if _, err := os.Stat(os.Getenv(addrEnv)); err == nil {
				os.Exit(0)
			}
			time.Sleep(50 * time.Millisecond)
		}
		os.Exit(1)
	case "listen-stubborn":
		// A server that does not stop on SIGTERM.
		signal.Ignore(syscall.SIGTERM)
		listen()
	case "interrupt-parent":
		// A program that signals docyard and ends before docyard has
		// looked at the signal.
		if parent, err := os.FindProcess(os.Getppid()); err == nil {
			_ = parent.Signal(os.Interrupt)
		}
		os.Exit(1)
	case "listen":
		listen()
	}
	os.Exit(m.Run())
}

// listen accepts connections on a port of its own until it is stopped,
// after writing its process ID and address to the file named by addrEnv.
func listen() {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		os.Exit(1)
	}
	file := os.Getenv(addrEnv)
	record := fmt.Sprintf("%d %s", os.Getpid(), ln.Addr())
	if os.WriteFile(file+".tmp", []byte(record), 0o644) != nil || os.Rename(file+".tmp", file) != nil {
		os.Exit(1)
	}
	for {
		conn, err := ln.Accept()
		if err != nil {
			os.Exit(1)
		}
		conn.Close()
	}
}

// childEnv names the helper the supervising helper runs.
const childEnv = "DOCYARD_PROC_TEST_CHILD"

// addrEnv names the file the listening helper writes its process ID and
// address to.
const addrEnv = "DOCYARD_PROC_TEST_ADDR"

// helper returns a deadline-bound command that runs this test binary in the
// given helper mode.
func helper(mode string) *proc.Cmd {
	cmd := proc.Command(os.Args[0])
	cmd.Env = append(os.Environ(), helperEnv+"="+mode)
	return cmd
}

func TestTimeoutDefault(t *testing.T) {
	t.Setenv(proc.TimeoutEnv, "")
	if got := proc.Timeout(); got != proc.DefaultTimeout {
		t.Errorf("Timeout: got %s, want %s", got, proc.DefaultTimeout)
	}
}

func TestTimeoutFromEnv(t *testing.T) {
	t.Setenv(proc.TimeoutEnv, "42")
	if got := proc.Timeout(); got != 42*time.Second {
		t.Errorf("Timeout: got %s, want 42s", got)
	}
}

func TestTimeoutIgnoresInvalid(t *testing.T) {
	for _, v := range []string{"abc", "0", "-1"} {
		t.Setenv(proc.TimeoutEnv, v)
		if got := proc.Timeout(); got != proc.DefaultTimeout {
			t.Errorf("Timeout(%q): got %s, want %s", v, got, proc.DefaultTimeout)
		}
	}
}

func TestRunSuccess(t *testing.T) {
	if err := helper("exit0").Run("helper"); err != nil {
		t.Errorf("Run: %v", err)
	}
}

// A non-zero exit is reported verbatim, labelled, and is not a timeout.
func TestRunExitError(t *testing.T) {
	err := helper("exit1").Run("probe")
	if err == nil {
		t.Fatal("Run: want error")
	}
	if !strings.HasPrefix(err.Error(), "probe: ") || strings.Contains(err.Error(), "timed out") {
		t.Errorf("Run: got %q, want a labelled non-timeout error", err)
	}
}

// The whole point of the package: a child that never returns is killed and
// reported as a timeout, not left to hang the docs build.
func TestRunTimesOut(t *testing.T) {
	t.Setenv(proc.TimeoutEnv, "1")
	start := time.Now()
	err := helper("hang").Run("sleeper")
	if err == nil || !strings.Contains(err.Error(), "timed out after 1s") {
		t.Fatalf("Run: got %v, want a timeout error", err)
	}
	if elapsed := time.Since(start); elapsed > 30*time.Second {
		t.Errorf("Run took %s; the deadline did not kill the child", elapsed)
	}
}

func TestOutput(t *testing.T) {
	out, err := helper("print").Output("printer")
	if err != nil || string(out) != "printed" {
		t.Errorf("Output: got %q, %v; want \"printed\"", out, err)
	}
	if _, err := helper("exit1").Output("probe"); err == nil || !strings.HasPrefix(err.Error(), "probe: ") {
		t.Errorf("Output: got %v, want a labelled error", err)
	}
}

func TestCombinedOutput(t *testing.T) {
	out, err := helper("print-both").CombinedOutput("printer")
	if err != nil || string(out) != "printed and warned" {
		t.Errorf("CombinedOutput: got %q, %v; want \"printed and warned\"", out, err)
	}
	if _, err := helper("exit1").CombinedOutput("probe"); err == nil || !strings.HasPrefix(err.Error(), "probe: ") {
		t.Errorf("CombinedOutput: got %v, want a labelled error", err)
	}
}

// The methods of exec.Cmd that would run a program without Run's deadline
// and supervision cannot be called on a proc.Cmd: each takes a value of a
// type no other package can make. CombinedOutput takes a label, as Run does.
func TestCmdHidesUnsupervisedMethods(t *testing.T) {
	cmd := reflect.TypeOf(&proc.Cmd{})
	for _, name := range []string{"Start", "Wait", "StdinPipe", "StdoutPipe", "StderrPipe"} {
		m, ok := cmd.MethodByName(name)
		if !ok {
			t.Errorf("proc.Cmd has no method %s", name)
			continue
		}
		// In(0) is the receiver.
		if m.Type.NumIn() != 2 || m.Type.In(1).PkgPath() == "" || token.IsExported(m.Type.In(1).Name()) {
			t.Errorf("%s %s can be called from another package", name, m.Type)
		}
	}
	m, ok := cmd.MethodByName("CombinedOutput")
	if !ok || m.Type.NumIn() != 2 || m.Type.In(1).Kind() != reflect.String {
		t.Errorf("CombinedOutput takes no label")
	}
}

// A deadline the caller chose is not the one TimeoutEnv sets, so its error
// does not name the variable.
func TestCommandTimeout(t *testing.T) {
	t.Setenv(proc.TimeoutEnv, "600")
	cmd := proc.CommandTimeout(time.Second, os.Args[0])
	cmd.Env = append(os.Environ(), helperEnv+"=hang")
	start := time.Now()
	err := cmd.Run("probe")
	if err == nil || err.Error() != "probe: timed out after 1s" {
		t.Fatalf("Run: got %v, want \"probe: timed out after 1s\"", err)
	}
	if elapsed := time.Since(start); elapsed > 30*time.Second {
		t.Errorf("Run took %s; the deadline did not kill the child", elapsed)
	}
}
