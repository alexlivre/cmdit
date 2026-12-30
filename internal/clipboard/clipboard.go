// Package clipboard provides cross-platform clipboard operations with optional
// native OS / OpenTUI clipboard integration and an internal fallback buffer.
package clipboard

// Clipboard stores cut/copied text and optionally syncs with the system clipboard.
type Clipboard struct {
	text        string
	systemRead  func() (string, error)
	systemWrite func(string) error
}

// New creates a new clipboard backed by the internal buffer.
func New() *Clipboard {
	return &Clipboard{}
}

// NewSystem creates a clipboard that tries the platform clipboard (Wayland, X11,
// Windows PowerShell, or custom provider) and falls back to the internal buffer.
func NewSystem() *Clipboard {
	return &Clipboard{
		systemRead:  platformRead,
		systemWrite: platformWrite,
	}
}

// SetSystemProvider overrides the system clipboard callbacks (e.g. OpenTUI native
// clipboard service or OSC 52 transport).
func (c *Clipboard) SetSystemProvider(readFn func() (string, error), writeFn func(string) error) {
	c.systemRead = readFn
	c.systemWrite = writeFn
}

// Copy stores text in the internal clipboard and best-effort writes to the OS clipboard.
func (c *Clipboard) Copy(text string) {
	c.text = text
	if c.systemWrite != nil && text != "" {
		_ = c.systemWrite(text)
	}
}

// Paste returns the clipboard contents, preferring the OS clipboard when available
// and non-empty.
func (c *Clipboard) Paste() string {
	if c.systemRead != nil {
		if sysText, err := c.systemRead(); err == nil && sysText != "" {
			c.text = sysText
			return sysText
		}
	}
	return c.text
}

// HasText returns true if the clipboard has content (internal or system).
func (c *Clipboard) HasText() bool {
	if len(c.text) > 0 {
		return true
	}
	if c.systemRead != nil {
		if sysText, err := c.systemRead(); err == nil && len(sysText) > 0 {
			c.text = sysText
			return true
		}
	}
	return false
}

// Clear empties the internal clipboard.
func (c *Clipboard) Clear() {
	c.text = ""
}
