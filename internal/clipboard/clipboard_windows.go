//go:build windows

package clipboard

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"strings"
	"time"
)

const cmdTimeout = 1500 * time.Millisecond

func platformRead() (string, error) {
	ps, err := exec.LookPath("powershell.exe")
	if err != nil {
		ps, err = exec.LookPath("pwsh.exe")
		if err != nil {
			return "", errors.New("powershell not available")
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, ps, "-NoProfile", "-NonInteractive", "-Command", "Get-Clipboard -Raw")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.ReplaceAll(string(out), "\r\n", "\n"), nil
}

func platformWrite(text string) error {
	ps, err := exec.LookPath("powershell.exe")
	if err != nil {
		ps, err = exec.LookPath("pwsh.exe")
		if err != nil {
			return errors.New("powershell not available")
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, ps, "-NoProfile", "-NonInteractive", "-Command",
		"$input | Out-String -Stream | Set-Clipboard")
	cmd.Stdin = bytes.NewBufferString(text)
	return cmd.Run()
}
