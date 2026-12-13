package editor

import (
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/alexlivre/cmdit/internal/buffer"
)

func newTestModel(text string) *Model {
	m := New()
	m.mode = ModeNormal
	m.config = DefaultConfig()
	m.buf = buffer.NewBufferFromString(text)
	m.cursor.SetPos(0, 0)
	m.syncGapToCursor()
	m.undoStack.Clear()
	m.savedID = 0
	m.modified = false
	m.hlCache = nil
	return m
}

func assertEditorInvariants(t *testing.T, m *Model, step int) {
	t.Helper()
	if m.cursor.Line < 0 || m.cursor.Line >= m.buf.LineCount() {
		t.Fatalf("step %d: cursor line %d out of range (count %d)", step, m.cursor.Line, m.buf.LineCount())
	}
	lineLen := len([]rune(m.buf.Line(m.cursor.Line)))
	if m.cursor.Col < 0 || m.cursor.Col > lineLen {
		t.Fatalf("step %d: cursor col %d out of range (line len %d)", step, m.cursor.Col, lineLen)
	}
	want := m.buf.Index(m.cursor.Line, m.cursor.Col)
	if got := m.buf.GapPosition(); got != want {
		t.Fatalf("step %d: gap %d != Index(%d,%d)=%d", step, got, m.cursor.Line, m.cursor.Col, want)
	}
}

func TestRandomEditingInvariants(t *testing.T) {
	entered := []rune{'\n', '\t', '\r', 'a', 'b', ' ', 'é', '界', 'x', '1'}
	rng := rand.New(rand.NewSource(7))
	original := "start\nsecond line\nthird"

	for run := 0; run < 10; run++ {
		m := newTestModel(original)
		for step := 0; step < 500; step++ {
			switch rng.Intn(12) {
			case 0, 1, 2, 3:
				r := entered[rng.Intn(len(entered))]
				m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
			case 4:
				m.Update(tea.KeyMsg{Type: tea.KeyEnter})
			case 5:
				m.Update(tea.KeyMsg{Type: tea.KeyTab})
			case 6:
				m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
			case 7:
				m.Update(tea.KeyMsg{Type: tea.KeyDelete})
			case 8:
				m.clipboard.Copy("pasted\n界")
				m.Update(tea.KeyMsg{Type: tea.KeyCtrlV})
			case 9:
				m.Update(tea.KeyMsg{Type: tea.KeyCtrlZ})
			case 10:
				m.Update(tea.KeyMsg{Type: tea.KeyCtrlY})
			case 11:
				m.Update(tea.KeyMsg{Type: tea.KeyLeft})
			}
			assertEditorInvariants(t, m, step)
		}
		for m.undoStack.CanUndo() {
			m.undo()
			assertEditorInvariants(t, m, -1)
		}
		if got := m.buf.String(); got != original {
			t.Fatalf("run %d: undo-all = %q, want %q", run, got, original)
		}
	}
}

func TestSelectionReplacementSingleUndo(t *testing.T) {
	m := newTestModel("one\ntwo\nthree")
	m.selStart = 0
	m.selEnd = len([]rune("one\ntwo\nthree"))
	m.selAnchor = 0

	m.insertTextAtAllCursors("X", "")
	if got := m.buf.String(); got != "X" {
		t.Fatalf("buffer = %q, want X", got)
	}
	m.undo()
	if got := m.buf.String(); got != "one\ntwo\nthree" {
		t.Fatalf("undo = %q", got)
	}
	if got := m.cursorPos(); got != 0 {
		t.Fatalf("undo cursor = %d, want 0", got)
	}
}

func TestReverseSelectionDeleteUndo(t *testing.T) {
	original := "abcdef"
	m := newTestModel(original)
	m.selStart = 4
	m.selEnd = 1
	m.selAnchor = 4
	m.setCursorPos(1)

	m.backspaceAtAllCursors()
	if got := m.buf.String(); got != "aef" {
		t.Fatalf("buffer = %q, want aef", got)
	}
	m.undo()
	if got := m.buf.String(); got != original {
		t.Fatalf("undo = %q, want %q", got, original)
	}
	if got := m.cursorPos(); got != 1 {
		t.Fatalf("cursor = %d, want 1", got)
	}
}

func TestCopyKeepsSelectionAndCutClearsIt(t *testing.T) {
	m := newTestModel("hello")
	m.selStart = 0
	m.selEnd = 5
	m.selAnchor = 0

	m.copy()
	if !m.hasSelection() {
		t.Fatal("copy must keep the selection")
	}
	m.cut()
	if m.hasSelection() {
		t.Fatal("cut must clear the selection")
	}
	if got := m.buf.String(); got != "" {
		t.Fatalf("cut buffer = %q", got)
	}
}

func TestSavePointTracksUndoRedo(t *testing.T) {
	dir := testTempDir(t)
	path := filepath.Join(dir, "savepoint.txt")
	m := newTestModel("")
	m.filename = path
	m.config.FormatOnSave = false

	m.save()
	if m.modified {
		t.Fatal("clean save must not mark modified")
	}

	m.insertText("a")
	if !m.modified {
		t.Fatal("typing after save must mark modified")
	}
	m.save()

	m.insertText("b")
	if !m.modified {
		t.Fatal("typing after the save point must mark modified")
	}
	m.undo()
	if m.modified {
		t.Fatalf("undo back to the save point must clear modified (buf %q)", m.buf.String())
	}
	m.redo()
	if !m.modified {
		t.Fatal("redo beyond the save point must mark modified")
	}
}

func TestTypingCoalescesAndNavigationBreaksBlock(t *testing.T) {
	m := newTestModel("")
	for _, r := range "hello" {
		m.handleRune([]rune{r})
	}
	if m.undoStack.Len() != 1 {
		t.Fatalf("typing should coalesce into one unit, got %d", m.undoStack.Len())
	}
	m.undo()
	if m.buf.String() != "" {
		t.Fatalf("one undo should remove hello, got %q", m.buf.String())
	}

	m = newTestModel("")
	for _, r := range "ab" {
		m.handleRune([]rune{r})
	}
	m.moveCursorLeft()
	m.handleRune([]rune{'X'})
	if m.undoStack.Len() != 2 {
		t.Fatalf("navigation should break the typing block, got %d units", m.undoStack.Len())
	}
	m.undo()
	if got := m.buf.String(); got != "ab" {
		t.Fatalf("first undo = %q, want ab", got)
	}
	m.undo()
	if got := m.buf.String(); got != "" {
		t.Fatalf("second undo = %q, want empty", got)
	}
}

func TestBackspaceCoalescesIntoOneUnit(t *testing.T) {
	m := newTestModel("")
	for _, r := range "abc" {
		m.handleRune([]rune{r})
	}
	for i := 0; i < 3; i++ {
		m.backspaceAtAllCursors()
	}
	if m.buf.String() != "" {
		t.Fatalf("buffer = %q", m.buf.String())
	}
	m.undo()
	if got := m.buf.String(); got != "abc" {
		t.Fatalf("one undo should restore abc, got %q", got)
	}
}

func TestShiftSelectionReplacesAndReduces(t *testing.T) {
	m := newTestModel("abcdef")
	m.setCursorPos(0)
	for i := 0; i < 3; i++ {
		m.handleKey(tea.KeyMsg{Type: tea.KeyShiftRight})
	}
	if !m.hasSelection() || m.selEnd-m.selStart != 3 {
		t.Fatalf("expected 3-rune selection, got [%d,%d]", m.selStart, m.selEnd)
	}
	m.handleKey(tea.KeyMsg{Type: tea.KeyShiftLeft})
	if m.selEnd-m.selStart != 2 {
		t.Fatalf("shift-left should reduce selection, got %d", m.selEnd-m.selStart)
	}
	if m.buf.String() != "abcdef" {
		t.Fatal("reducing a selection must not delete text")
	}
	m.handleRune([]rune{'X'})
	if got := m.buf.String(); got != "Xcdef" {
		t.Fatalf("replace selection = %q, want Xcdef", got)
	}
}

func TestShiftClickExtendsSelection(t *testing.T) {
	m := newTestModel("abc\ndef")
	prefix := m.lineNumberWidth() + 1

	m.handleMouse(tea.MouseMsg{
		Button: tea.MouseButtonLeft,
		Action: tea.MouseActionPress,
		X:      prefix + 1,
		Y:      0,
	})
	if got := m.cursorPos(); got != 1 {
		t.Fatalf("click cursor = %d, want 1", got)
	}

	m.handleMouse(tea.MouseMsg{
		Button: tea.MouseButtonLeft,
		Action: tea.MouseActionPress,
		X:      prefix + 2,
		Y:      1,
		Shift:  true,
	})
	start, end := m.normalizedSelection()
	if start != 1 || end != 6 {
		t.Fatalf("selection = [%d,%d), want [1,6)", start, end)
	}
	if !m.hasSelection() {
		t.Fatal("shift+click did not create a selection")
	}
}

func TestPasteAtThreeCursorsOneUndo(t *testing.T) {
	m := newTestModel("aaa bbb ccc")
	m.setCursorPos(0)
	m.extraCursors = []EditorCursor{{Line: 0, Col: 4}, {Line: 0, Col: 8}}
	m.clipboard.Copy("x")

	m.paste()
	if got := m.buf.String(); got != "xaaa xbbb xccc" {
		t.Fatalf("paste = %q", got)
	}
	m.undo()
	if got := m.buf.String(); got != "aaa bbb ccc" {
		t.Fatalf("undo = %q", got)
	}
}

func TestBackspaceAndDeleteJoinLines(t *testing.T) {
	m := newTestModel("á\nb")
	m.setCursorPos(len([]rune("á\n")))
	m.syncGapToCursor()
	m.backspaceAtAllCursors()
	if got := m.buf.String(); got != "áb" {
		t.Fatalf("backspace join = %q", got)
	}
	if m.cursor.Line != 0 || m.cursor.Col != 1 {
		t.Fatalf("cursor = (%d,%d), want (0,1)", m.cursor.Line, m.cursor.Col)
	}

	m = newTestModel("á\nb")
	m.setCursorPos(1)
	m.syncGapToCursor()
	m.deleteForwardAtAllCursors()
	if got := m.buf.String(); got != "áb" {
		t.Fatalf("delete join = %q", got)
	}
	if m.cursor.Line != 0 || m.cursor.Col != 1 {
		t.Fatalf("cursor = (%d,%d), want (0,1)", m.cursor.Line, m.cursor.Col)
	}
}

func TestFormatOnSaveIsUndoable(t *testing.T) {
	if _, err := exec.LookPath("gofmt"); err != nil {
		t.Skipf("gofmt not available: %v", err)
	}

	dir := testTempDir(t)
	path := filepath.Join(dir, "unformatted.go")
	original := "package main\nfunc main(){x:=1\n_ = x}\n"
	if err := os.WriteFile(path, []byte(original), 0644); err != nil {
		t.Fatal(err)
	}

	m, err := NewWithFile(path)
	if err != nil {
		t.Fatal(err)
	}
	m.config.FormatOnSave = true
	m.config.AutoSaveEnabled = false
	m.setCursorPos(0)
	m.save()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) == original {
		t.Fatal("file should have been formatted")
	}
	if m.buf.String() == original {
		t.Fatal("buffer should hold the formatted text")
	}
	if m.modified {
		t.Fatal("a successful save must clear modified")
	}

	m.undo()
	if got := m.buf.String(); got != original {
		t.Fatalf("undo after format = %q, want original", got)
	}
	if !m.modified {
		t.Fatal("undo after format must leave the buffer dirty")
	}
}

func TestFormatterTimeoutKeepsTextAndSavesOriginal(t *testing.T) {
	prev, had := formatters["timeoutlang"]
	defer func() {
		if had {
			formatters["timeoutlang"] = prev
		} else {
			delete(formatters, "timeoutlang")
		}
	}()
	if runtime.GOOS == "windows" {
		formatters["timeoutlang"] = struct {
			cmd  string
			args []string
		}{cmd: "ping", args: []string{"-n", "10", "127.0.0.1"}}
	} else {
		formatters["timeoutlang"] = struct {
			cmd  string
			args []string
		}{cmd: "sleep", args: []string{"10"}}
	}

	path := filepath.Join(testTempDir(t), "slow.txt")
	m := newTestModel("original")
	m.filename = path
	m.language = "timeoutlang"
	m.config.FormatOnSave = true

	start := time.Now()
	if !m.saveTo(path, false, false) {
		t.Fatal("save failed")
	}
	if elapsed := time.Since(start); elapsed > 6*time.Second {
		t.Fatalf("formatter timeout did not bound save: %v", elapsed)
	}
	if got := m.buf.String(); got != "original" {
		t.Fatalf("buffer changed on formatter timeout: %q", got)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "original" {
		t.Fatalf("saved content = %q, want original", data)
	}
}

func TestFormatOnSaveWritesOnce(t *testing.T) {
	if _, err := exec.LookPath("gofmt"); err != nil {
		t.Skipf("gofmt not available: %v", err)
	}
	dir := testTempDir(t)
	path := filepath.Join(dir, "once.go")
	original := "package main\nfunc main(){x:=1\n_ = x}\n"
	if err := os.WriteFile(path, []byte(original), 0644); err != nil {
		t.Fatal(err)
	}
	formatted, err := NewWithFile(path)
	if err != nil {
		t.Fatal(err)
	}
	formatted.language = "Go"
	want, _ := formatted.formatBuffer()

	m, err := NewWithFile(path)
	if err != nil {
		t.Fatal(err)
	}
	m.config.FormatOnSave = true
	m.save()

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatalf("saved bytes = %q, want formatted %q", got, want)
	}
}
