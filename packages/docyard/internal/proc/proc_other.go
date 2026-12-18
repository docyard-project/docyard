//go:build !linux && !darwin

package proc

import (
	"os"
	"os/exec"
)

func kill(p *os.Process) error { return p.Kill() }

func run(cmd *exec.Cmd) error { return cmd.Run() }
