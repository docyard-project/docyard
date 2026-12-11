package proc_test

import (
	"os"
	"strings"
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
	case "hang":
		// Far longer than any deadline under test: the point is that the
		// parent kills it, not that it finishes.
		time.Sleep(10 * time.Minute)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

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
