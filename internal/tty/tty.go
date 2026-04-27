// Package tty provides tty-aware printing.
package tty

import (
	"fmt"
	"io"
	"os"
	"sync"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"
)

var isTTY = sync.OnceValue(func() bool {
	return term.IsTerminal(os.Stdout.Fd())
})

var testOutput io.Writer = nil

func SetTestOutput(w io.Writer) {
	testOutput = w
}

func ResetTestOutput() {
	testOutput = nil
}

func out() io.Writer {
	if testOutput != nil {
		return testOutput
	}
	return os.Stdout
}

// Println handles println, striping ansi sequences if stdout is not a tty.
func Println(s string) {
	w := out()
	if testOutput == nil && isTTY() {
		fmt.Fprintln(w, s)
		return
	}
	if testOutput == nil {
		fmt.Fprintln(w, ansi.Strip(s))
		return
	}
	fmt.Fprintln(w, s)
}
