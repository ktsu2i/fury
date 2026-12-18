package main

import (
	"os"
	"testing"
)

func TestMainRunsCLI(t *testing.T) {
	code := -1
	exit = func(c int) { code = c }
	t.Cleanup(func() { exit = os.Exit })
	args := os.Args
	t.Cleanup(func() { os.Args = args })
	os.Args = []string{"fury", "--version"}
	main()
	if code != 0 {
		t.Errorf("exit code = %d", code)
	}
}
