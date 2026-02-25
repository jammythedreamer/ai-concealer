package ui

import (
	"fmt"
	"os"

	"github.com/charmbracelet/huh/spinner"
	"golang.org/x/term"
)

// RunWithSpinner shows a spinner while fn executes. In non-TTY environments
// (CI, piped output) it falls back to a simple text message.
func RunWithSpinner(title string, fn func() error) error {
	if !term.IsTerminal(int(os.Stderr.Fd())) {
		fmt.Fprintln(os.Stderr, title+"...")
		return fn()
	}

	var fnErr error
	action := func() {
		fnErr = fn()
	}

	if err := spinner.New().Title(title).Action(action).Run(); err != nil {
		return err
	}
	return fnErr
}
