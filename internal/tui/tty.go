package tui

import (
	"os"

	"github.com/charmbracelet/lipgloss"
)

// openTTY opens /dev/tty for direct terminal access, which allows bubbletea
// to render and receive input even when stdin/stdout are redirected (e.g.
// inside $() command substitution used by the shell integration function).
// It also redirects the lipgloss default renderer to the TTY so that color
// capabilities are detected from the real terminal, not from os.Stdout (which
// is a pipe inside the shell wrapper's $() substitution).
func openTTY() (*os.File, error) {
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}
	// When os.Stdout is a pipe (shell wrapper's $() substitution), lipgloss
	// detects capabilities from the pipe rather than the real terminal. Fix
	// both issues by querying the TTY directly and setting explicit overrides
	// (SetColorProfile / SetHasDarkBackground set explicitColorProfile /
	// explicitBackgroundColor = true, bypassing any sync.Once cached value).
	ttyRenderer := lipgloss.NewRenderer(tty)
	lipgloss.SetColorProfile(ttyRenderer.ColorProfile())
	lipgloss.SetHasDarkBackground(ttyRenderer.HasDarkBackground())
	lipgloss.DefaultRenderer().SetOutput(ttyRenderer.Output())
	return tty, nil
}
