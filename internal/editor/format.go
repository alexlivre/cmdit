package editor

import (
	"context"
	"os/exec"
	"strings"
	"time"

	"github.com/alexlivre/cmdit/internal/buffer"
)

// formatters maps language names (lowercase) to their formatting command.
var formatters = map[string]struct {
	cmd  string
	args []string
}{
	"go":     {cmd: "gofmt"},
	"python": {cmd: "black", args: []string{"--quiet", "-"}},
	"rust":   {cmd: "rustfmt"},
}

const formatterTimeout = 2 * time.Second

// formatBuffer runs the appropriate formatter on the buffer content.
// On timeout or error it returns the original text unchanged.
func (m *Model) formatBuffer() (string, error) {
	text := m.buf.String()
	lang := strings.ToLower(m.language)

	fmtr, ok := formatters[lang]
	if !ok || fmtr.cmd == "" {
		return text, nil
	}
	if _, err := exec.LookPath(fmtr.cmd); err != nil {
		return text, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), formatterTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, fmtr.cmd, fmtr.args...)
	cmd.Stdin = strings.NewReader(text)
	output, err := cmd.Output()
	if err != nil {
		return text, nil
	}
	return string(output), nil
}

// applyFormat formats the buffer and records the change as one undo unit.
// The previous history is preserved.
func (m *Model) applyFormat() error {
	oldText := m.buf.String()
	formatted, err := m.formatBuffer()
	if err != nil || formatted == oldText {
		return err
	}

	pos := m.cursorPos()
	m.buf = buffer.NewBufferFromString(formatted)
	m.undoStack.Push(buffer.Operation{Pos: 0, Old: oldText, New: formatted})
	m.invalidateSearchIndex()
	m.setCursorPos(pos)
	m.syncGapToCursor()
	m.modified = m.modifiedNow()
	m.sendDidChange()
	return nil
}
