//go:build linux || darwin

package proc

import (
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"
	"unsafe"
)

// grace is how long the processes of a command get to exit after a signal
// before they are killed.
const grace = 5 * time.Second

// Each command runs in a process group of its own, which also holds every
// process the command starts (Nuxt's workers, Wrangler's runtime). A signal
// to the group reaches all of them, so none outlives docyard.

func kill(p *os.Process) error { return syscall.Kill(-p.Pid, syscall.SIGKILL) }

func run(cmd *exec.Cmd) error {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Setpgid = true
	// In a terminal, the command's group takes docyard's place in the
	// foreground, as a shell's job would: it reads the terminal and gets
	// Ctrl-C and Ctrl-Z there. Outside the foreground a read or a mode
	// change (Wrangler's key shortcuts, an ssh password prompt) would stop it.
	tty, interactive, foreground := terminal()
	if foreground {
		cmd.SysProcAttr.Foreground = true
		cmd.SysProcAttr.Ctty = tty
	}

	// Watch the signals that stop docyard, except those it was started to
	// ignore (nohup ignores SIGHUP): watching one would stop ignoring it.
	var watched []os.Signal
	for _, s := range []os.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP} {
		if !signal.Ignored(s) {
			watched = append(watched, s)
		}
	}
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, watched...)
	// In a terminal, a stopped command (Ctrl-Z) stops docyard too.
	children := make(chan os.Signal, 1)
	if interactive {
		signal.Notify(children, syscall.SIGCHLD)
	}

	if err := cmd.Start(); err != nil {
		if foreground {
			setForeground(tty, syscall.Getpgrp())
		}
		signal.Stop(signals)
		signal.Stop(children)
		return err
	}
	group := cmd.Process.Pid
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	var caught syscall.Signal
	var escalate *time.Timer
	var err error
wait:
	for {
		select {
		case s := <-signals:
			if caught == 0 {
				caught = s.(syscall.Signal)
				_ = syscall.Kill(-group, caught)
				// A stopped command acts on the signal only once continued.
				_ = syscall.Kill(-group, syscall.SIGCONT)
				escalate = time.AfterFunc(grace, func() { _ = syscall.Kill(-group, syscall.SIGKILL) })
			} else {
				// A second signal does not wait.
				_ = syscall.Kill(-group, syscall.SIGKILL)
			}
		case <-children:
			if caught == 0 && stopped(group) {
				suspend(tty, group)
			}
		case err = <-done:
			break wait
		}
	}
	if escalate != nil {
		escalate.Stop()
	}
	stop(group)
	if interactive && foregroundGroup(tty) == group {
		setForeground(tty, syscall.Getpgrp())
	}
	signal.Stop(signals)
	signal.Stop(children)

	// The signal that stopped the command stops docyard as well, as it would
	// have without the command. In the foreground, Ctrl-C reached only the
	// command, which reports it by its own end.
	if caught != 0 {
		raise(caught)
	}
	if status, ok := cmd.ProcessState.Sys().(syscall.WaitStatus); foreground && ok &&
		status.Signaled() && status.Signal() == syscall.SIGINT {
		raise(syscall.SIGINT)
	}
	return err
}

// suspend stops docyard after its command was stopped, by Ctrl-Z or by
// reading the terminal from the background, so that the shell sees a
// stopped job and gets the terminal back. When the shell continues docyard
// (fg or bg), it continues the command, in the foreground after fg.
func suspend(tty, group int) {
	if foregroundGroup(tty) == group {
		setForeground(tty, syscall.Getpgrp())
	}
	// Stop docyard, and wait to be continued: kill may return before
	// another thread takes the stop. Where no shell could continue docyard
	// (an orphaned process group), the kernel drops the signal instead, and
	// the timeout lets the command go on.
	continued := make(chan os.Signal, 1)
	signal.Notify(continued, syscall.SIGCONT)
	_ = syscall.Kill(syscall.Getpid(), syscall.SIGTSTP)
	select {
	case <-continued:
	case <-time.After(time.Second):
	}
	signal.Stop(continued)
	if foregroundGroup(tty) == syscall.Getpgrp() {
		setForeground(tty, group)
	}
	_ = syscall.Kill(-group, syscall.SIGCONT)
}

// stopped reports whether the first process of the command is stopped,
// consuming that report. Unlike a wait for its end, this leaves its exit to
// be collected by exec.
func stopped(pid int) bool {
	const pPID = 1 // idtype_t P_PID, on Linux and macOS
	// siginfo_t: 128 bytes on Linux, 104 on macOS. Its first field,
	// si_signo, stays 0 unless a stop is reported.
	var info [128]byte
	_, _, errno := syscall.Syscall6(syscall.SYS_WAITID, pPID, uintptr(pid),
		uintptr(unsafe.Pointer(&info[0])), syscall.WSTOPPED|syscall.WNOHANG, 0, 0)
	return errno == 0 && *(*int32)(unsafe.Pointer(&info[0])) != 0
}

// stop ends the processes left in a group after its first process exited.
func stop(group int) {
	if syscall.Kill(-group, syscall.SIGTERM) != nil {
		return // none left
	}
	_ = syscall.Kill(-group, syscall.SIGCONT)
	for deadline := time.Now().Add(grace); time.Now().Before(deadline); {
		time.Sleep(20 * time.Millisecond)
		if syscall.Kill(-group, 0) != nil {
			return
		}
	}
	_ = syscall.Kill(-group, syscall.SIGKILL)
}

// raise ends docyard by sig.
func raise(sig syscall.Signal) {
	signal.Reset(sig)
	_ = syscall.Kill(syscall.Getpid(), sig)
	// The signal ends the process before this returns.
	time.Sleep(time.Second)
}

// terminal finds the terminal on docyard's standard streams, and whether
// docyard runs in its foreground.
func terminal() (tty int, interactive, foreground bool) {
	for fd := 0; fd <= 2; fd++ {
		var pgrp int32
		if ioctl(fd, syscall.TIOCGPGRP, &pgrp) == nil {
			return fd, true, int(pgrp) == syscall.Getpgrp()
		}
	}
	return 0, false, false
}

// foregroundGroup is the process group in the terminal's foreground.
func foregroundGroup(tty int) int {
	var pgrp int32
	if ioctl(tty, syscall.TIOCGPGRP, &pgrp) != nil {
		return -1
	}
	return int(pgrp)
}

// setForeground puts a process group in the terminal's foreground. A process
// outside the foreground that does so gets SIGTTOU, which would stop docyard.
func setForeground(tty, group int) {
	ignored := signal.Ignored(syscall.SIGTTOU)
	signal.Ignore(syscall.SIGTTOU)
	pgrp := int32(group)
	_ = ioctl(tty, syscall.TIOCSPGRP, &pgrp)
	if !ignored {
		signal.Reset(syscall.SIGTTOU)
	}
}

func ioctl(fd int, request uint, pgrp *int32) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), uintptr(request), uintptr(unsafe.Pointer(pgrp)))
	if errno != 0 {
		return errno
	}
	return nil
}
