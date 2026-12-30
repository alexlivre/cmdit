package editor

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"strings"

	"github.com/alexb/cmdit/internal/buffer"
)

type formatterSpec struct {
	cmd  string
	args []string
}

// formatters maps language names (lowercase) to candidate formatting commands.
var formatters = map[string][]formatterSpec{
	"go":         {{cmd: "gofmt"}},
	"python":     {{cmd: "ruff", args: []string{"format", "-"}}, {cmd: "black", args: []string{"--quiet", "-"}}},
	"rust":       {{cmd: "rustfmt"}},
	"javascript": {{cmd: "prettier", args: []string{"--parser", "babel"}}},
	"jsx":        {{cmd: "prettier", args: []string{"--parser", "babel"}}},
	"typescript": {{cmd: "prettier", args: []string{"--parser", "typescript"}}},
	"tsx":        {{cmd: "prettier", args: []string{"--parser", "typescript"}}},
	"css":        {{cmd: "prettier", args: []string{"--parser", "css"}}},
	"html":       {{cmd: "prettier", args: []string{"--parser", "html"}}},
	"markdown":   {{cmd: "prettier", args: []string{"--parser", "markdown"}}},
	"yaml":       {{cmd: "prettier", args: []string{"--parser", "yaml"}}},
	"bash":       {{cmd: "shfmt"}},
	"toml":       {{cmd: "taplo", args: []string{"fmt", "-"}}},
}

// formatBuffer runs the appropriate formatter on the buffer content.
// JSON is formatted natively without external binaries.
// Returns the formatted text, or the original text if no formatter is available.
func (m *Model) formatBuffer() (string, error) {
	text := m.buf.String()
	lang := strings.ToLower(m.language)

	if lang == "json" {
		var out bytes.Buffer
		indent := strings.Repeat(" ", m.tabWidth())
		if err := json.Indent(&out, []byte(text), "", indent); err != nil {
			return text, nil
		}
		out.WriteByte('\n')
		return out.String(), nil
	}

	candidates, ok := formatters[lang]
	if !ok {
		return text, nil
	}

	for _, fmtr := range candidates {
		if fmtr.cmd == "" {
			continue
		}
		if _, err := exec.LookPath(fmtr.cmd); err != nil {
			continue
		}
		cmd := exec.Command(fmtr.cmd, fmtr.args...)
		cmd.Stdin = strings.NewReader(text)
		output, err := cmd.Output()
		if err != nil {
			return text, nil
		}
		return strings.ReplaceAll(string(output), "\r\n", "\n"), nil
	}

	return text, nil
}

// applyFormat formats the buffer and replaces its content while preserving the
// undo history as a single composite operation so Ctrl+Z reverts the format.
func (m *Model) applyFormat() error {
	before := m.buf.String()
	formatted, err := m.formatBuffer()
	if err != nil || formatted == before {
		return nil
	}

	cursorPos := m.buf.GapPosition()
	// Undo replays composite operations in reverse order, Redo replays forward:
	// - Undo: delete formatted, then insert before.
	// - Redo: delete before (case "insert"), then insert formatted (case "delete").
	m.undoStack.PushComposite([]buffer.Operation{
		{Type: "insert", Pos: 0, Text: before},
		{Type: "delete", Pos: 0, Text: formatted},
	})

	m.buf = buffer.NewBufferFromString(formatted)
	if cursorPos < m.buf.Len() {
		m.moveGapTo(cursorPos)
	} else {
		m.moveGapTo(m.buf.Len())
	}
	m.cursor.Line, m.cursor.Col = m.buf.LineCol(m.buf.GapPosition())
	m.modified = true
	m.sendDidChange()
	return nil
}

func (m *Model) tabWidth() int {
	if m.config.TabWidth > 0 && m.config.TabWidth <= 16 {
		return m.config.TabWidth
	}
	return 4
}
