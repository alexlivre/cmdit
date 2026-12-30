package editor

import (
	"testing"

	"github.com/alexb/cmdit/internal/buffer"
	"github.com/alexb/cmdit/internal/fileio"
)

func TestDuplicateDeleteMoveLine(t *testing.T) {
	m := New()
	m.mode = ModeNormal
	m.buf = buffer.NewBufferFromString("alpha\nbeta\ngamma")
	m.SetCursorPos(1, 2)

	m.DuplicateLine()
	if got := m.buf.String(); got != "alpha\nbeta\nbeta\ngamma" {
		t.Fatalf("after DuplicateLine: got %q", got)
	}

	m.MoveLineDown()
	if got := m.buf.String(); got != "alpha\nbeta\ngamma\nbeta" {
		t.Fatalf("after MoveLineDown: got %q", got)
	}

	m.MoveLineUp()
	if got := m.buf.String(); got != "alpha\nbeta\nbeta\ngamma" {
		t.Fatalf("after MoveLineUp: got %q", got)
	}

	m.DeleteLine()
	if got := m.buf.String(); got != "alpha\nbeta\ngamma" {
		t.Fatalf("after DeleteLine: got %q", got)
	}
}

func TestToggleComment(t *testing.T) {
	m := New()
	m.mode = ModeNormal
	m.language = "Go"
	m.buf = buffer.NewBufferFromString("  x := 1\n  y := 2")
	m.selStart = 0
	m.selEnd = m.buf.Len()

	m.ToggleComment()
	if got := m.buf.String(); got != "  // x := 1\n  // y := 2" {
		t.Fatalf("commented: got %q", got)
	}

	m.selStart = 0
	m.selEnd = m.buf.Len()
	m.ToggleComment()
	if got := m.buf.String(); got != "  x := 1\n  y := 2" {
		t.Fatalf("uncommented: got %q", got)
	}
}

func TestReplaceAllUndoable(t *testing.T) {
	m := New()
	m.mode = ModeReplace
	orig := "foo bar foo baz FOO"
	m.buf = buffer.NewBufferFromString(orig)
	m.searchQuery = "foo"
	m.replaceQuery = "qux"

	n := m.ReplaceAll()
	if n != 3 {
		t.Fatalf("expected 3 replacements, got %d", n)
	}
	if got := m.buf.String(); got != "qux bar qux baz qux" {
		t.Fatalf("after ReplaceAll: got %q", got)
	}
	m.undo()
	if got := m.buf.String(); got != orig {
		t.Fatalf("after undo: got %q, want %q", got, orig)
	}
}

func TestBracketMatchAndStats(t *testing.T) {
	m := New()
	m.mode = ModeNormal
	m.buf = buffer.NewBufferFromString("fn(a, [b, c])")
	m.SetCursorPos(0, 2)

	_, _, cl, cc, ok := m.FindMatchingBracket()
	if !ok || cl != 0 || cc != 12 {
		t.Fatalf("expected match at (0,12), got (%d,%d,%v)", cl, cc, ok)
	}

	st := m.Stats()
	if st.Lines != 1 || st.Words != 3 || st.LineEnding != fileio.LineEndingLF {
		t.Fatalf("unexpected stats: %+v", st)
	}
}
