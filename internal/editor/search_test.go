package editor

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestLiveSearchUpdatesWithoutEnter(t *testing.T) {
	m := newTestModel("foo bar foo")
	m.mode = ModeSearch
	m.viewport.Resize(80, 24)

	for _, r := range "foo" {
		m.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if len(m.searchMatches) != 2 {
		t.Fatalf("live matches = %d, want 2", len(m.searchMatches))
	}
}

func TestSearchNextWrapsAround(t *testing.T) {
	m := newTestModel("foo bar foo")
	m.mode = ModeSearch
	m.searchQuery = "foo"
	m.performSearch()
	m.searchCurrent = len(m.searchMatches) - 1

	m.searchNext(1)
	if m.searchCurrent != 0 {
		t.Fatalf("searchCurrent = %d, want 0", m.searchCurrent)
	}
	if got := m.cursorPos(); got != 0 {
		t.Fatalf("cursor = %d, want 0", got)
	}
	m.searchNext(-1)
	if m.searchCurrent != len(m.searchMatches)-1 {
		t.Fatalf("searchCurrent = %d, want %d", m.searchCurrent, len(m.searchMatches)-1)
	}
}

func TestReplaceCurrentOneUndo(t *testing.T) {
	m := newTestModel("foo bar foo")
	m.mode = ModeReplace
	m.searchQuery = "foo"
	m.replaceQuery = "baz"
	m.performSearch()
	m.searchCurrent = 0

	m.replaceCurrent()
	if got := m.buf.String(); got != "baz bar foo" {
		t.Fatalf("buffer = %q, want baz bar foo", got)
	}
	m.undo()
	if got := m.buf.String(); got != "foo bar foo" {
		t.Fatalf("undo = %q", got)
	}
}

func TestReplaceAllSingleUndo(t *testing.T) {
	m := newTestModel("foo bar foo baz foo")
	m.searchQuery = "foo"
	m.replaceQuery = "x"
	m.performSearch()

	m.replaceAll()
	if got := m.buf.String(); got != "x bar x baz x" {
		t.Fatalf("buffer = %q", got)
	}
	m.undo()
	if got := m.buf.String(); got != "foo bar foo baz foo" {
		t.Fatalf("undo = %q", got)
	}
}

func TestLargeBufferDisablesLiveSearch(t *testing.T) {
	m := newTestModel(strings.Repeat("a", liveSearchRuneLimit+1))
	m.mode = ModeSearch
	m.viewport.Resize(80, 24)

	m.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	if len(m.searchMatches) != 0 {
		t.Fatalf("live search must be off above the limit, got %d matches", len(m.searchMatches))
	}
	if m.searchLiveAvailable() {
		t.Fatal("searchLiveAvailable should be false")
	}
	bar := m.renderSearchBar()
	if !strings.Contains(bar, "Enter to search") {
		t.Fatalf("bar = %q, want Enter to search", bar)
	}
}

func TestSearchBackspaceMultibyte(t *testing.T) {
	m := newTestModel("olá")
	m.mode = ModeSearch
	m.viewport.Resize(80, 24)
	for _, r := range "olá" {
		m.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if m.searchQuery != "olá" {
		t.Fatalf("query = %q, want olá", m.searchQuery)
	}
	m.handleKey(tea.KeyMsg{Type: tea.KeyBackspace})
	if m.searchQuery != "ol" {
		t.Fatalf("query after backspace = %q, want ol", m.searchQuery)
	}
}

func TestSearchFocusTogglesWithTab(t *testing.T) {
	m := newTestModel("foo")
	m.mode = ModeReplace
	m.viewport.Resize(80, 24)

	m.handleKey(tea.KeyMsg{Type: tea.KeyTab})
	if m.searchFocus != SearchFocusReplace {
		t.Fatalf("focus = %v, want replace", m.searchFocus)
	}
	m.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'b'}})
	if m.replaceQuery != "b" {
		t.Fatalf("replaceQuery = %q", m.replaceQuery)
	}
	if m.searchQuery != "" {
		t.Fatalf("searchQuery = %q, want empty", m.searchQuery)
	}
	if !strings.Contains(m.renderSearchBar(), "[Replace: b]") {
		t.Fatalf("bar does not show focused replace field: %q", m.renderSearchBar())
	}
}

func TestScrolloffKeepsMargin(t *testing.T) {
	var sb strings.Builder
	for i := 0; i < 100; i++ {
		sb.WriteString("line\n")
	}
	m := newTestModel(sb.String())
	m.viewport.Resize(80, 10)
	m.setCursorPos(m.buf.Index(50, 0))
	m.syncGapToCursor()
	m.ensureCursorVisible()

	if got := m.viewport.ScrollY(); got != 43 {
		t.Fatalf("scrollY = %d, want 43 (2-line margin)", got)
	}
	if m.cursor.Line-m.viewport.ScrollY() > 10-1-2 {
		t.Fatalf("cursor row %d too close to the bottom", m.cursor.Line-m.viewport.ScrollY())
	}
}

func TestSearchDoesNotMarkModified(t *testing.T) {
	m := newTestModel("foo")
	m.mode = ModeSearch
	m.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}})
	if m.modified {
		t.Fatal("search must not mark the buffer modified")
	}
}
