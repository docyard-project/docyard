package proc

import (
	"os/exec"
	"runtime"
	"syscall"
)

// endWithDocyard has Linux send the program SIGTERM when docyard dies without
// ending it first, as SIGKILL makes it. The kernel sends that signal when the
// thread that started the program ends, not the process. Go ends a thread
// only when a goroutine locked to it exits, so the caller keeps the starting
// thread locked to itself until the program has ended (release unlocks it):
// no other goroutine can take that thread and end it in the meantime.
func endWithDocyard(cmd *exec.Cmd) (release func()) {
	runtime.LockOSThread()
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Pdeathsig = syscall.SIGTERM
	return runtime.UnlockOSThread
}
