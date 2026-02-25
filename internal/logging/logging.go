// Package logging provides leveled logging to stderr for the aic CLI.
package logging

import (
	"fmt"
	"os"

	"github.com/charmbracelet/lipgloss"
)

// Level controls the verbosity of log output.
type Level int

const (
	LevelNormal  Level = iota // default, only Info and Error
	LevelVerbose              // includes operational details
	LevelDebug                // includes internal state dumps
)

var current Level = LevelNormal

var (
	successStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
	errorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Bold(true)
	mutedStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
)

// SetLevel sets the global log verbosity.
func SetLevel(l Level) { current = l }

// GetLevel returns the current log verbosity.
func GetLevel() Level { return current }

// SetFromFlags derives the log level from CLI flags.
func SetFromFlags(verbose, debug bool) {
	switch {
	case debug:
		current = LevelDebug
	case verbose:
		current = LevelVerbose
	default:
		current = LevelNormal
	}
}

// Verbose logs a message when the verbosity is LevelVerbose or higher.
func Verbose(format string, args ...any) {
	if current >= LevelVerbose {
		fmt.Fprintf(os.Stderr, mutedStyle.Render("[verbose]")+" "+format+"\n", args...)
	}
}

// Debug logs a message when the verbosity is LevelDebug.
func Debug(format string, args ...any) {
	if current >= LevelDebug {
		fmt.Fprintf(os.Stderr, mutedStyle.Render("[debug]")+" "+format+"\n", args...)
	}
}

// Info writes an informational message to stderr (always visible).
func Info(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	fmt.Fprintln(os.Stderr, successStyle.Render("▸")+" "+msg)
}

// Error writes an error-prefixed message to stderr (always visible).
func Error(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	fmt.Fprintln(os.Stderr, errorStyle.Render("error:")+" "+msg)
}
