//go:build !windows

package clipboard

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"time"
)

const cmdTimeout = 800 * time.Millisecond

func platformRead() (string, error) {
	// Wayland
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		if path, err := exec.LookPath("wl-paste"); err == nil {
			out, err := runCmd(path, []string{"--no-newline"}, "")
			if err == nil {
				return out, nil
			}
		}
	}
	// X11
	if os.Getenv("DISPLAY") != "" {
		if path, err := exec.LookPath("xclip"); err == nil {
			out, err := runCmd(path, []string{"-selection", "clipboard", "-o"}, "")
			if err == nil {
				return out, nil
			}
		}
		if path, err := exec.LookPath("xsel"); err == nil {
			out, err := runCmd(path, []string{"--clipboard", "--output"}, "")
			if err == nil {
				return out, nil
			}
		}
	}
	// macOS
	if path, err := exec.LookPath("pbpaste"); err == nil {
		return runCmd(path, nil, "")
	}
	return "", errors.New("no system clipboard tool available")
}

func platformWrite(text string) error {
	// Wayland
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		if path, err := exec.LookPath("wl-copy"); err == nil {
			if _, err := runCmd(path, nil, text); err == nil {
				return nil
			}
		}
	}
	// X11
	if os.Getenv("DISPLAY") != "" {
		if path, err := exec.LookPath("xclip"); err == nil {
			if _, err := runCmd(path, []string{"-selection", "clipboard"}, text); err == nil {
				return nil
			}
		}
		if path, err := exec.LookPath("xsel"); err == nil {
			if _, err := runCmd(path, []string{"--clipboard", "--input"}, text); err == nil {
				return nil
			}
		}
	}
	// macOS
	if path, err := exec.LookPath("pbcopy"); err == nil {
		_, err := runCmd(path, nil, text)
		return err
	}
	return errors.New("no system clipboard tool available")
}

func runCmd(bin string, args []string, stdin string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	if stdin != "" {
		cmd.Stdin = bytes.NewBufferString(stdin)
	}
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}
