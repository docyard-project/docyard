//go:build !linux && !darwin

package proc

import "os/exec"

// Supervise does nothing on this system: a program runs as exec runs it.
func Supervise() {}

// Unsupervise does nothing on this system.
func Unsupervise() {}

func run(cmd *exec.Cmd) error { return cmd.Run() }
