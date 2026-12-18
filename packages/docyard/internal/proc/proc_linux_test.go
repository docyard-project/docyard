package proc_test

import (
	"syscall"
	"testing"
	"time"
)

// When docyard itself is killed (SIGKILL, which it cannot catch), Linux sends
// its server SIGTERM.
func TestKillOfDocyardStopsTheServer(t *testing.T) {
	docyard, addr := supervise(t, "listen")
	if err := docyard.Process.Signal(syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	if !stops(addr, 5*time.Second) {
		t.Errorf("the server at %s still runs after docyard was killed", addr)
	}
}
