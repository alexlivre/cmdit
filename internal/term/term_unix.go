//go:build !windows

package term

import (
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/sys/unix"
)

// RawState holds saved POSIX termios attributes so the terminal is cleanly restored.
type RawState struct {
	fd      int
	termios unix.Termios
	active  bool
}

// EnterRaw switches stdin into non-canonical raw mode without echo or signal translation.
func EnterRaw() (*RawState, error) {
	fd := int(os.Stdin.Fd())
	orig, err := unix.IoctlGetTermios(fd, ioctlGetTermios)
	if err != nil {
		return nil, err
	}
	raw := *orig
	// Disable input processing: break, CR->NL, parity, strip, XON/XOFF
	raw.Iflag &^= unix.IGNBRK | unix.BRKINT | unix.PARMRK | unix.ISTRIP | unix.INLCR | unix.IGNCR | unix.ICRNL | unix.IXON
	// Keep OPOST off so OpenTUI emits exact CR+LF sequences
	raw.Oflag &^= unix.OPOST
	// Disable canonical mode, echo, extended input, and ISIG (so Ctrl+C/Z/Q work as editor shortcuts)
	raw.Lflag &^= unix.ECHO | unix.ECHONL | unix.ICANON | unix.ISIG | unix.IEXTEN
	raw.Cflag &^= unix.CSIZE | unix.PARENB
	raw.Cflag |= unix.CS8
	// Block until at least 1 byte arrives so Go's os.Stdin.Read does not turn a
	// VTIME=1 timeout (0-byte read) into a spurious io.EOF that kills the input loop.
	raw.Cc[unix.VMIN] = 1
	raw.Cc[unix.VTIME] = 0

	if err := unix.IoctlSetTermios(fd, ioctlSetTermios, &raw); err != nil {
		return nil, err
	}
	return &RawState{fd: fd, termios: *orig, active: true}, nil
}

// Restore restores the terminal's original termios state.
func (s *RawState) Restore() {
	if s == nil || !s.active {
		return
	}
	_ = unix.IoctlSetTermios(s.fd, ioctlSetTermios, &s.termios)
	s.active = false
}

// GetSize returns the current terminal window size in cells.
func GetSize() Size {
	for _, f := range []*os.File{os.Stdout, os.Stdin, os.Stderr} {
		if ws, err := unix.IoctlGetWinsize(int(f.Fd()), unix.TIOCGWINSZ); err == nil && ws.Col > 0 && ws.Row > 0 {
			return Size{Width: int(ws.Col), Height: int(ws.Row)}
		}
	}
	return Size{Width: 80, Height: 24}
}

// WatchResize sends the new terminal size on the returned channel whenever SIGWINCH fires.
func WatchResize(done <-chan struct{}) <-chan Size {
	out := make(chan Size, 4)
	sig := make(chan os.Signal, 2)
	signal.Notify(sig, syscall.SIGWINCH)
	go func() {
		defer signal.Stop(sig)
		defer close(out)
		for {
			select {
			case <-done:
				return
			case <-sig:
				select {
				case out <- GetSize():
				default:
				}
			}
		}
	}()
	return out
}

// IsTTY returns true if both stdin and stdout are attached to a terminal.
func IsTTY() bool {
	_, errIn := unix.IoctlGetTermios(int(os.Stdin.Fd()), ioctlGetTermios)
	_, errOut := unix.IoctlGetTermios(int(os.Stdout.Fd()), ioctlGetTermios)
	return errIn == nil && errOut == nil
}
