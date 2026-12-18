package proc

import "os/exec"

// endWithDocyard does nothing on macOS, which cannot signal a program when
// its parent dies.
func endWithDocyard(*exec.Cmd) (release func()) { return func() {} }
