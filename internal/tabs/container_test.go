package tabs

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/alexlivre/cmdit/internal/editor"
)

func writeTabFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestNewWithOptionsOpensOneTabPerFile(t *testing.T) {
	dir := testTempDir(t)
	paths := []string{
		writeTabFile(t, dir, "a.txt", "a"),
		writeTabFile(t, dir, "b.txt", "b"),
		writeTabFile(t, dir, "c.txt", "c"),
	}
	sc := NewWithOptions(paths)
	if sc.HasSplit() {
		t.Fatal("CLI files should open in a single pane")
	}
	if len(sc.left.tabs) != 3 {
		t.Fatalf("tabs = %d, want 3", len(sc.left.tabs))
	}
	if sc.left.activeIdx != 0 {
		t.Fatalf("active = %d, want 0", sc.left.activeIdx)
	}
	if got := sc.left.ActiveEditor().Filename(); got != paths[0] {
		t.Fatalf("active file = %q, want %q", got, paths[0])
	}
}

func TestNewWithOptionsNonexistentFile(t *testing.T) {
	missing := filepath.Join(testTempDir(t), "missing.txt")
	sc := NewWithOptions([]string{missing})
	ed := sc.left.ActiveEditor()
	if ed.Filename() != missing {
		t.Fatalf("filename = %q, want %q", ed.Filename(), missing)
	}
	if ed.CurrentMode() != editor.ModeNormal {
		t.Fatalf("mode = %v, want normal", ed.CurrentMode())
	}
	if ed.Buffer().Len() != 0 {
		t.Fatalf("buffer should be empty, got %q", ed.Buffer().String())
	}
}

func TestNewTabReceivesCurrentSize(t *testing.T) {
	tm := New()
	tm.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	tm.Update(tea.KeyMsg{Type: tea.KeyCtrlT})

	ed := tm.ActiveEditor()
	view := ed.View()
	lines := strings.Split(view, "\n")
	if len(lines) != 29 {
		t.Fatalf("editor view has %d lines, want 29 (30 - tab bar - status)", len(lines))
	}
	for i, line := range lines {
		if got := ansi.StringWidth(line); got != 100 {
			t.Fatalf("line %d width = %d, want 100", i, got)
		}
	}
}

func TestSplitPanesReceiveSize(t *testing.T) {
	path := writeTabFile(t, testTempDir(t), "pane.txt", "hello\nworld\n")
	m, err := editor.NewWithFile(path)
	if err != nil {
		t.Fatal(err)
	}
	tm := newTabManager()
	tm.addTab(m)
	sc := NewSingle(tm)
	sc.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	sc.Update(tea.KeyMsg{Type: tea.KeyCtrlBackslash})

	if !sc.HasSplit() {
		t.Fatal("ctrl+\\ should create a split")
	}
	leftW, _, rightW, _ := sc.calculateSizes()

	rightFile, err := editor.NewWithFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sc.right.addTab(rightFile)
	sc.right.activeIdx = len(sc.right.tabs) - 1

	leftView := strings.Split(sc.left.ActiveEditor().View(), "\n")
	rightView := strings.Split(sc.right.ActiveEditor().View(), "\n")
	for _, line := range leftView {
		if got := ansi.StringWidth(line); got != leftW {
			t.Fatalf("left width = %d, want %d", got, leftW)
		}
	}
	for _, line := range rightView {
		if got := ansi.StringWidth(line); got != rightW {
			t.Fatalf("right width = %d, want %d", got, rightW)
		}
	}
}

func TestGlobalQuitConfirmSaveAll(t *testing.T) {
	dir := testTempDir(t)
	tm := newTabManager()
	tm.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	var paths []string
	for i := 0; i < 3; i++ {
		path := writeTabFile(t, dir, fmt.Sprintf("f%d.txt", i), "")
		paths = append(paths, path)
		m, err := editor.NewWithFile(path)
		if err != nil {
			t.Fatal(err)
		}
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
		tm.addTab(m)
	}

	tm.Update(tea.KeyMsg{Type: tea.KeyCtrlQ})
	if !tm.quitConfirm {
		t.Fatal("ctrl+q with dirty tabs must open the global dialog")
	}
	tm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	if tm.quitConfirm {
		t.Fatal("C should cancel the global dialog")
	}

	tm.Update(tea.KeyMsg{Type: tea.KeyCtrlQ})
	_, cmd := tm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'S'}})
	if cmd == nil || !tm.QuitRequested() {
		t.Fatal("S should save all and quit")
	}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != "x" {
			t.Fatalf("%s = %q, want x", path, data)
		}
	}
}

func TestGlobalQuitSaveFailureKeepsEditorOpen(t *testing.T) {
	tm := newTabManager()
	m := editor.New()
	m.SetFilename(filepath.Join(testTempDir(t), "missing", "file.txt"))
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	tm.addTab(m)

	tm.Update(tea.KeyMsg{Type: tea.KeyCtrlQ})
	_, cmd := tm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'S'}})
	if cmd != nil || tm.QuitRequested() {
		t.Fatal("a failed save must keep the editor open")
	}
	if tm.quitError == "" {
		t.Fatal("expected a visible save error")
	}
	if !tm.anyModified() {
		t.Fatal("the failed tab must remain dirty")
	}
}

func TestTabBarCellWidthAndOverflow(t *testing.T) {
	tm := newTabManager()
	tm.width = 80
	tm.height = 24
	for i := 0; i < 6; i++ {
		m := editor.New()
		m.SetFilename(fmt.Sprintf("very-long-file-name-%d.go", i))
		tm.addTab(m)
	}
	tm.activeIdx = 2

	bar := tm.renderTabBar()
	if got := ansi.StringWidth(bar); got != 80 {
		t.Fatalf("tab bar width = %d, want 80", got)
	}
	plain := ansi.Strip(bar)
	if !strings.Contains(plain, "very-long-file-nam") {
		t.Fatalf("tab names not truncated with ellipsis: %q", plain)
	}
	if !strings.Contains(plain, "×") {
		t.Fatalf("active tab missing: %q", plain)
	}
	if !strings.Contains(plain, "+") {
		t.Fatalf("overflow indicator missing: %q", plain)
	}
}

func TestAutoSaveTickSavesAllTabs(t *testing.T) {
	home := testTempDir(t)
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	tm := newTabManager()
	var paths []string
	for i := 0; i < 3; i++ {
		path := writeTabFile(t, testTempDir(t), fmt.Sprintf("tab-%d.txt", i), "")
		m, err := editor.NewWithFile(path)
		if err != nil {
			t.Fatal(err)
		}
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
		tm.addTab(m)
		paths = append(paths, path)
	}

	sc := NewSingle(tm)
	sc.Update(autoSaveMsg{})

	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != "x" {
			t.Fatalf("%s = %q, want autosaved content", filepath.Base(path), data)
		}
	}
}
