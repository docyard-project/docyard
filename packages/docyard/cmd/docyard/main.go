package main

import (
	"os"

	"github.com/docyard-project/docyard/packages/docyard/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
