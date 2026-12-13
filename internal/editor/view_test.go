package editor

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/alexlivre/cmdit/internal/buffer"
)

func viewTestModel(text string, width, height int) *Model {
	m := New()
	m.mode = ModeNormal
	m.config = DefaultConfig()
	m.buf = buffer.NewBufferFromString(text)
	m.viewport.Resize(width, height)
	m.width = width
	m.height = height + 1
	m.syncGapToCursor()
	return m
}

func TestViewExactDimensionsAndEscapedControls(t *testing.T) {
	m := viewTestModel("\t界abc\x1b[31m\n"+strings.Repeat("x", 60)+"\nolá", 40, 10)
	view := m.View()
	lines := strings.Split(view, "\n")
	if len(lines) != 11 {
		t.Fatalf("view has %d lines, want 11 (10 content + status)", len(lines))
	}
	for i, line := range lines {
		if got := ansi.StringWidth(line); got != 40 {
			t.Fatalf("line %d width = %d, want 40 (%q)", i, got, ansi.Strip(line))
		}
	}
	stripped := ansi.Strip(view)
	if strings.ContainsRune(stripped, 0x1b) {
		t.Fatal("buffer ESC reached the screen instead of caret notation")
	}
	if !strings.Contains(stripped, "^[[31m") {
		t.Fatal("control characters should be rendered as caret notation")
	}
}

func TestStatusBarPriorityAndOneLine(t *testing.T) {
	m := viewTestModel("hello", 40, 10)
	m.filename = "main.go"
	m.language = "Go"
	m.cursor.SetPos(0, 2)

	status := m.renderStatus()
	if strings.Contains(status, "\n") {
		t.Fatal("status bar must stay on one line")
	}
	plain := ansi.Strip(status)
	if got := ansi.StringWidth(status); got != 40 {
		t.Fatalf("status width = %d, want 40", got)
	}
	if !strings.Contains(plain, "main.go") || !strings.Contains(plain, "L:1 C:3") {
		t.Fatalf("status lost file/position: %q", plain)
	}
	if strings.Contains(plain, "Ctrl+S") {
		t.Fatalf("hints should be dropped at 40 cells: %q", plain)
	}

	m.errorMessage = "boom"
	m.errorTime = time.Now()
	errStatus := m.renderStatus()
	if strings.Contains(errStatus, "\n") {
		t.Fatal("error status must stay on one line")
	}
	if got := ansi.StringWidth(errStatus); got != 40 {
		t.Fatalf("error status width = %d, want 40", got)
	}
	if !strings.Contains(ansi.Strip(errStatus), "ERROR: boom") {
		t.Fatalf("error not shown: %q", ansi.Strip(errStatus))
	}
}

func TestWrappedCursorKeepsSubRow(t *testing.T) {
	long := strings.Repeat("0123456789", 10)
	m := viewTestModel(long, 20, 5)
	m.config.WordWrap = true
	m.setCursorPos(99)
	m.syncGapToCursor()
	m.ensureCursorVisible()

	if got := m.viewport.ScrollSubRow(); got != 1 {
		t.Fatalf("scrollSubRow = %d, want 1", got)
	}
	content := m.renderContent()
	if !strings.Contains(ansi.Strip(content), "7890123456") {
		t.Fatalf("tail band not visible: %q", ansi.Strip(content))
	}
}

func TestSearchHighlightWithSyntaxKeepsWidth(t *testing.T) {
	m := viewTestModel("var s = \"hello world\"\n", 60, 4)
	m.language = "Go"
	m.searchQuery = "world"
	m.performSearch()
	m.searchCurrent = 0

	content := m.renderContent()
	for i, line := range strings.Split(content, "\n") {
		if got := ansi.StringWidth(line); got != 60 {
			t.Fatalf("line %d width = %d, want 60", i, got)
		}
	}
	plain := ansi.Strip(content)
	if strings.Count(plain, "world") != 1 {
		t.Fatalf("match text count = %d, want 1 (%q)", strings.Count(plain, "world"), plain)
	}
	if !strings.Contains(plain, "hello world") {
		t.Fatalf("syntax content corrupted: %q", plain)
	}
}

func TestWordWrapWidth(t *testing.T) {
	m := viewTestModel(strings.Repeat("word ", 30), 30, 6)
	m.config.WordWrap = true
	view := m.View()
	for i, line := range strings.Split(view, "\n") {
		if got := ansi.StringWidth(line); got != 30 {
			t.Fatalf("line %d width = %d, want 30", i, got)
		}
	}
}
