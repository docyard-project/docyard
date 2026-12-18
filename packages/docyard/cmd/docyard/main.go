package main

import (
	"os"

	"github.com/docyard-project/docyard/packages/docyard/internal/cli"
	"github.com/docyard-project/docyard/packages/docyard/internal/proc"
)

func main() {
	proc.Supervise()
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
