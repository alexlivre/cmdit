// Package term provides cross-platform raw terminal mode, size detection,
// resize notifications, and environment hints for OpenTUI on Linux and Windows.
package term

import "os"

// Size represents terminal dimensions in character cells.
type Size struct {
	Width  int
	Height int
}

// HostEnv collects terminal-relevant environment variables to pass to
// OpenTUI's AttachRendererWithEnv for accurate capability detection across
// Windows Terminal, Linux consoles, SSH, tmux, screen, and Zellij.
func HostEnv() map[string]string {
	keys := []string{
		"TERM",
		"COLORTERM",
		"TERM_PROGRAM",
		"TERM_PROGRAM_VERSION",
		"WT_SESSION",
		"TMUX",
		"TMUX_PANE",
		"ZELLIJ",
		"STY",
		"SSH_TTY",
		"SSH_CONNECTION",
		"SSH_CLIENT",
		"LANG",
		"LC_ALL",
		"LC_CTYPE",
		"KONSOLE_VERSION",
		"KITTY_WINDOW_ID",
		"ALACRITTY_SOCKET",
		"WEZTERM_EXECUTABLE",
		"WEZTERM_UNIX_SOCKET",
		"VTE_VERSION",
		"CI",
		"NO_COLOR",
		"FORCE_COLOR",
	}
	env := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := os.LookupEnv(k); ok && v != "" {
			env[k] = v
		}
	}
	return env
}
