// Package clipboard provides clipboard operations for the editor.
// The internal clipboard is the source of paste; OSC52 is write-only.
package clipboard

import (
	"errors"
	"io"

	osc52 "github.com/aymanbagabas/go-osc52/v2"
)

// ErrTooLarge is returned when the text exceeds the publisher's byte cap.
var ErrTooLarge = errors.New("clipboard: text exceeds OSC52 limit")

// Clipboard stores cut/copied text.
type Clipboard struct {
	text string
}

// New creates a new clipboard.
func New() *Clipboard {
	return &Clipboard{}
}

// Copy stores text in the clipboard.
func (c *Clipboard) Copy(text string) {
	c.text = text
}

// Paste returns the clipboard contents.
func (c *Clipboard) Paste() string {
	return c.text
}

// HasText returns true if the clipboard has content.
func (c *Clipboard) HasText() bool {
	return len(c.text) > 0
}

// Clear empties the clipboard.
func (c *Clipboard) Clear() {
	c.text = ""
}

// Publisher publishes text to the terminal clipboard.
type Publisher interface {
	Publish(text string) error
}

// OSC52Publisher writes an OSC52 sequence to W. It never reads the clipboard.
type OSC52Publisher struct {
	MaxBytes int
	W        io.Writer
}

// Publish emits a base64-encoded OSC52 sequence for text. Texts above MaxBytes
// are refused instead of truncated. A nil writer is a no-op.
func (p OSC52Publisher) Publish(text string) error {
	if p.W == nil {
		return nil
	}
	if p.MaxBytes > 0 && len(text) > p.MaxBytes {
		return ErrTooLarge
	}
	_, err := osc52.New(text).WriteTo(p.W)
	return err
}
