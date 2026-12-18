package main

import (
	"os"

	"github.com/ktsu2i/fury/internal/cli"
)

var exit = os.Exit // tests replace it

func main() {
	exit(cli.Main(os.Args[1:], os.Stdout, os.Stderr))
}
