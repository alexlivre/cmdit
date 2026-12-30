package editor

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/alexb/cmdit/internal/buffer"
)

func TestFormatOnSaveToggle(t *testing.T) {
	m := New()
	m.mode = ModeNormal

	initial := m.config.FormatOnSave

	m.executeAction("file.toggle-format-on-save")

	if m.config.FormatOnSave == initial {
		t.Errorf("FormatOnSave should have toggled, but remained %v", initial)
	}
}

func TestFormatNoFormatter(t *testing.T) {
	m := New()
	m.mode = ModeNormal
	m.language = "plaintext"
	m.buf.InsertString("hello world")

	result, err := m.formatBuffer()
	if err != nil {
		t.Fatalf("formatBuffer: %v", err)
	}
	if result != "hello world" {
		t.Errorf("expected unchanged text, got '%s'", result)
	}
}

func TestFormatGoFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.go")

	code := "package main\nfunc main(){x:=1\nfmt.Println(x)}\n"
	os.WriteFile(path, []byte(code), 0644)

	m, err := NewWithFile(path)
	if err != nil {
		t.Fatalf("NewWithFile: %v", err)
	}
	m.mode = ModeNormal
	m.config.FormatOnSave = true

	m.save()

	data, _ := os.ReadFile(path)
	if string(data) == code {
		t.Error("file should be formatted")
	}
}

func TestFormatPreservesUndo(t *testing.T) {
	m := New()
	m.mode = ModeNormal
	m.language = "Go"
	orig := "package main\nfunc main(){}\n"
	m.buf = buffer.NewBufferFromString(orig)
	m.undoStack.Push(buffer.Operation{Type: "insert", Pos: 0, Text: "test"})

	if !m.undoStack.CanUndo() {
		t.Fatal("should have undo before format")
	}

	if err := m.applyFormat(); err != nil {
		t.Fatalf("applyFormat: %v", err)
	}

	if !m.undoStack.CanUndo() {
		t.Fatal("undo stack should be preserved after format")
	}
	if m.buf.String() == orig {
		t.Fatal("expected gofmt to format code")
	}
	m.undo()
	if m.buf.String() != orig {
		t.Errorf("undo after format should restore original; got %q, want %q", m.buf.String(), orig)
	}
}

func TestFormatBuiltinJSON(t *testing.T) {
	m := New()
	m.mode = ModeNormal
	m.language = "JSON"
	m.buf = buffer.NewBufferFromString(`{"a":1,"b":[2,3]}`)

	out, err := m.formatBuffer()
	if err != nil {
		t.Fatalf("formatBuffer JSON: %v", err)
	}
	want := "{\n    \"a\": 1,\n    \"b\": [\n        2,\n        3\n    ]\n}\n"
	if out != want {
		t.Errorf("got:\n%s\nwant:\n%s", out, want)
	}
}
