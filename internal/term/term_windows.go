//go:build windows

package term

import (
	"os"
	"time"

	"golang.org/x/sys/windows"
)

// RawState holds saved Windows console modes for clean restoration on exit.
type RawState struct {
	inHandle  windows.Handle
	outHandle windows.Handle
	inMode    uint32
	outMode   uint32
	active    bool
}

// EnterRaw enables Virtual Terminal input & output processing on Windows Console
// (Windows 10+, Windows Terminal, PowerShell, cmd.exe) and disables line/echo/ctrl-C processing.
func EnterRaw() (*RawState, error) {
	inH := windows.Handle(os.Stdin.Fd())
	outH := windows.Handle(os.Stdout.Fd())

	var inMode, outMode uint32
	if err := windows.GetConsoleMode(inH, &inMode); err != nil {
		return nil, err
	}
	if err := windows.GetConsoleMode(outH, &outMode); err != nil {
		return nil, err
	}

	rawIn := inMode
	rawIn &^= windows.ENABLE_ECHO_INPUT | windows.ENABLE_LINE_INPUT | windows.ENABLE_PROCESSED_INPUT
	rawIn |= windows.ENABLE_VIRTUAL_TERMINAL_INPUT | windows.ENABLE_WINDOW_INPUT | windows.ENABLE_MOUSE_INPUT | windows.ENABLE_EXTENDED_FLAGS
	rawIn &^= windows.ENABLE_QUICK_EDIT_MODE

	rawOut := outMode
	rawOut |= windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING | windows.DISABLE_NEWLINE_AUTO_RETURN | windows.ENABLE_PROCESSED_OUTPUT

	if err := windows.SetConsoleMode(inH, rawIn); err != nil {
		return nil, err
	}
	if err := windows.SetConsoleMode(outH, rawOut); err != nil {
		_ = windows.SetConsoleMode(inH, inMode)
		return nil, err
	}

	return &RawState{
		inHandle:  inH,
		outHandle: outH,
		inMode:    inMode,
		outMode:   outMode,
		active:    true,
	}, nil
}

// Restore restores the original Windows console modes.
func (s *RawState) Restore() {
	if s == nil || !s.active {
		return
	}
	_ = windows.SetConsoleMode(s.inHandle, s.inMode)
	_ = windows.SetConsoleMode(s.outHandle, s.outMode)
	s.active = false
}

// GetSize queries the active Windows console viewport size.
func GetSize() Size {
	outH := windows.Handle(os.Stdout.Fd())
	var info windows.ConsoleScreenBufferInfo
	if err := windows.GetConsoleScreenBufferInfo(outH, &info); err == nil {
		w := int(info.Window.Right - info.Window.Left + 1)
		h := int(info.Window.Bottom - info.Window.Top + 1)
		if w > 0 && h > 0 {
			return Size{Width: w, Height: h}
		}
	}
	return Size{Width: 80, Height: 24}
}

// WatchResize polls the Windows console buffer dimensions and reports changes.
func WatchResize(done <-chan struct{}) <-chan Size {
	out := make(chan Size, 4)
	go func() {
		defer close(out)
		prev := GetSize()
		ticker := time.NewTicker(120 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				cur := GetSize()
				if cur != prev {
					prev = cur
					select {
					case out <- cur:
					default:
					}
				}
			}
		}
	}()
	return out
}

// IsTTY returns true if stdin and stdout are valid Windows console handles.
func IsTTY() bool {
	var m uint32
	if err := windows.GetConsoleMode(windows.Handle(os.Stdin.Fd()), &m); err != nil {
		return false
	}
	if err := windows.GetConsoleMode(windows.Handle(os.Stdout.Fd()), &m); err != nil {
		return false
	}
	return true
}
