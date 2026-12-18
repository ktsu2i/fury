package main

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMainRunsCLI(t *testing.T) {
	code := -1
	exit = func(c int) { code = c }
	t.Cleanup(func() { exit = os.Exit })
	args := os.Args
	t.Cleanup(func() { os.Args = args })
	os.Args = []string{"fury", "--version"}
	main()
	assert.Equal(t, 0, code, "exit code")
}
