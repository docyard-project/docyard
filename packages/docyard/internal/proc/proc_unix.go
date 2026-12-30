//go:build linux || darwin

package proc

import (
	"os"
	"os/exec"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// grace is how long a program gets to exit after docyard passed it a signal,
// before it is killed.
const grace = 5 * time.Second

// sup holds what Supervise needs: the signals to catch, and the programs
// running now.
var sup struct {
	sync.Mutex
	on      bool
	users   int // calls of Supervise not yet undone by Unsupervise
	watched []os.Signal
	active  int // programs starting or running
	running map[*os.Process]bool
	signals chan os.Signal
	relayed chan struct{} // closed once relay has acted on every signal
	caught  syscall.Signal
	kill    *time.Timer
}

// Supervise makes the programs that Run starts end with docyard. Only the
// command line calls it, first thing: a program that loads docyard as a
// library keeps its own signal handling.
//
// While a program runs, docyard catches SIGINT, SIGTERM, and SIGHUP, except
// those it was started to ignore (nohup ignores SIGHUP): catching one would
// stop ignoring it. Ctrl-C reaches the program from the terminal as well, so
// docyard waits for it. SIGTERM and SIGHUP, which `kill` sends to docyard
// alone, docyard passes on. A program still running after a grace period is
// killed. docyard then ends by the signal it caught, as it would have without
// the program: a shell reports 130 after Ctrl-C and 143 after SIGTERM.
//
// The programs stay in docyard's process group, so a signal to the whole
// group (Ctrl-C, Ctrl-Z, a supervisor's kill) reaches them directly. On
// Linux, a program also gets SIGTERM when docyard is killed outright.
func Supervise() {
	sup.Lock()
	defer sup.Unlock()
	sup.users++
	if sup.on {
		return
	}
	sup.on = true
	sup.running = map[*os.Process]bool{}
	sup.watched = nil
	for _, s := range []os.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP} {
		if !signal.Ignored(s) {
			sup.watched = append(sup.watched, s)
		}
	}
}

// Unsupervise undoes one Supervise, for a program that loads docyard as a
// library and runs the command line in it: once each call is undone, the
// programs Run starts later leave signals to that program again. A program
// running now stays supervised until it ends.
func Unsupervise() {
	sup.Lock()
	defer sup.Unlock()
	if sup.users == 0 {
		return
	}
	sup.users--
	if sup.users == 0 {
		sup.on = false
	}
}

func run(cmd *exec.Cmd) error {
	sup.Lock()
	on := sup.on
	sup.Unlock()
	if !on {
		return cmd.Run()
	}
	release := endWithDocyard(cmd)
	defer release()
	begin()
	if err := cmd.Start(); err != nil {
		end(nil)
		return err
	}
	add(cmd.Process)
	err := cmd.Wait()
	end(cmd.Process)
	return err
}

// begin starts catching signals before the first program starts, so that
// none arrives unhandled while it starts.
func begin() {
	sup.Lock()
	defer sup.Unlock()
	sup.active++
	if sup.active == 1 && len(sup.watched) > 0 {
		sup.signals = make(chan os.Signal, 1)
		sup.relayed = make(chan struct{})
		signal.Notify(sup.signals, sup.watched...)
		go relay(sup.signals, sup.relayed)
	}
}

func add(p *os.Process) {
	sup.Lock()
	defer sup.Unlock()
	sup.running[p] = true
	if sup.caught != 0 && sup.caught != syscall.SIGINT {
		_ = p.Signal(sup.caught)
	}
}

// end stops catching signals after the last program ended. When docyard
// caught one, it ends by it now.
func end(p *os.Process) {
	sup.Lock()
	delete(sup.running, p)
	sup.active--
	if sup.active > 0 {
		sup.Unlock()
		return
	}
	signals, relayed := sup.signals, sup.relayed
	sup.signals = nil
	sup.Unlock()
	if signals != nil {
		// A program can end before relay has seen the signal that ended
		// it, so wait for relay before reading what was caught.
		signal.Stop(signals)
		close(signals)
		<-relayed
	}
	sup.Lock()
	if sup.active > 0 {
		// Another program started meanwhile; its end raises the signal.
		sup.Unlock()
		return
	}
	if sup.kill != nil {
		sup.kill.Stop()
		sup.kill = nil
	}
	caught := sup.caught
	sup.Unlock()
	if caught != 0 {
		raise(caught)
	}
}

// relay acts on the signals docyard catches while programs run.
func relay(signals chan os.Signal, relayed chan struct{}) {
	defer close(relayed)
	for s := range signals {
		sig := s.(syscall.Signal)
		sup.Lock()
		if sup.caught == 0 {
			sup.caught = sig
			sup.kill = time.AfterFunc(grace, killRunning)
		}
		// Ctrl-C reached the programs from the terminal already.
		if sig != syscall.SIGINT {
			for p := range sup.running {
				_ = p.Signal(sig)
			}
		}
		sup.Unlock()
	}
}

func killRunning() {
	sup.Lock()
	defer sup.Unlock()
	for p := range sup.running {
		_ = p.Kill()
	}
}

// raise ends docyard by sig.
func raise(sig syscall.Signal) {
	signal.Reset(sig)
	_ = syscall.Kill(syscall.Getpid(), sig)
	// The signal ends the process before this returns.
	time.Sleep(time.Second)
	os.Exit(128 + int(sig))
}
