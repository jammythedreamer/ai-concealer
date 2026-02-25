package ui

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/jammythedreamer/ai-concealer/internal/linker"
)

var (
	Success = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
	Error   = lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Bold(true)
	Warning = lipgloss.NewStyle().Foreground(lipgloss.Color("11"))
	Info    = lipgloss.NewStyle().Foreground(lipgloss.Color("14"))
	Muted   = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	Bold    = lipgloss.NewStyle().Bold(true)
)

func StatusIcon(s linker.FileStatus) string {
	switch s {
	case linker.StatusSynced:
		return Success.Render("✓")
	case linker.StatusModified:
		return Warning.Render("△")
	case linker.StatusNotBackedUp:
		return Error.Render("!")
	case linker.StatusVaultOnly:
		return Info.Render("↓")
	default:
		return Muted.Render("?")
	}
}

func StatusLabel(s linker.FileStatus) string {
	label := s.String()
	switch s {
	case linker.StatusSynced:
		return Success.Render(label)
	case linker.StatusModified:
		return Warning.Render(label)
	case linker.StatusNotBackedUp:
		return Error.Render(label)
	case linker.StatusVaultOnly:
		return Info.Render(label)
	default:
		return Muted.Render(label)
	}
}

// HintedError is an error with an actionable hint for the user.
type HintedError struct {
	Msg  string
	Hint string
}

func (e *HintedError) Error() string {
	return e.Msg
}

func ErrorWithHint(msg, hint string) error {
	return &HintedError{Msg: msg, Hint: hint}
}

// FormatError renders an error to stderr. If the error carries a hint, the
// hint is printed on a separate line in a muted style.
func FormatError(err error) {
	if err == nil {
		return
	}
	fmt.Fprintln(os.Stderr, Error.Render("error: ")+err.Error())
	if he, ok := err.(*HintedError); ok && he.Hint != "" {
		fmt.Fprintln(os.Stderr, Muted.Render("  hint: "+he.Hint))
	}
}

// SyncNew renders a "new file" line.
func SyncNew(path string) string {
	return Success.Render("  + ") + path + Muted.Render(" (new)")
}

// SyncModified renders a "modified file" line.
func SyncModified(path string) string {
	return Warning.Render("  △ ") + path + Muted.Render(" (modified)")
}

// SyncUnchanged renders an "unchanged" summary.
func SyncUnchanged(count int) string {
	return Muted.Render(fmt.Sprintf("  ✓ %d files unchanged", count))
}

// VaultMarker renders the current-vault indicator.
func VaultMarker(isCurrent bool) string {
	if isCurrent {
		return Success.Render("* ")
	}
	return "  "
}

// KeyValue renders a key-value pair with aligned formatting.
func KeyValue(key, value string) string {
	return Muted.Render(key+": ") + value
}

// SummaryLine builds a dot-separated summary string from counts, e.g. "3 synced · 1 modified".
func SummaryLine(parts []string) string {
	return Muted.Render(strings.Join(parts, " · "))
}
