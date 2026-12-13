// Package editor implements the main Bubble Tea model for the cmdit editor.
package editor

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/alexlivre/cmdit/internal/buffer"
	"github.com/alexlivre/cmdit/internal/clipboard"
	"github.com/alexlivre/cmdit/internal/command"
	"github.com/alexlivre/cmdit/internal/fileio"
	"github.com/alexlivre/cmdit/internal/highlight"
	"github.com/alexlivre/cmdit/internal/lsp"
	"github.com/alexlivre/cmdit/internal/render"
	"github.com/alexlivre/cmdit/internal/renderer"
)

var buildVersion = "dev"

// SetBuildVersion injects the version reported by the welcome screen.
func SetBuildVersion(v string) {
	if v != "" {
		buildVersion = v
	}
}

// Mode represents the current editor mode.
type Mode int

const (
	ModeNormal Mode = iota
	ModeConfirm
	ModeSearch
	ModeReplace
	ModePalette
	ModeFilePicker
	ModeSaveAs
	ModeRename
	ModeWelcome
	ModeGoToLine
)

// ConfirmAction identifies which confirmation dialog is active.
type ConfirmAction int

const (
	ConfirmQuit ConfirmAction = iota
	ConfirmCloseTab
	ConfirmOverwrite
)

// SearchFocus selects which field of the replace bar has focus.
type SearchFocus int

const (
	SearchFocusFind SearchFocus = iota
	SearchFocusReplace
)

const (
	tabDisplayWidth     = 4
	maxRecentFiles      = 10
	liveSearchRuneLimit = 1_000_000
)

type recentFile struct {
	Path     string    `json:"path"`
	OpenedAt time.Time `json:"opened_at"`
}

type recentList struct {
	Version int          `json:"version"`
	Files   []recentFile `json:"files"`
}

// CloseRequested returns true when the editor wants its container to close this tab.
func (m *Model) CloseRequested() bool {
	return m.closeRequested
}

// ConfirmCloseTabMode puts the editor in confirmation mode for closing a tab.
func (m *Model) ConfirmCloseTabMode() {
	m.mode = ModeConfirm
	m.confirmAction = ConfirmCloseTab
}

// EditorCursor holds a cursor with its resolved gap position for multi-cursor editing.
type EditorCursor struct {
	Line   int
	Col    int
	GapPos int
}

// Model is the main Bubble Tea model for the editor.
type Model struct {
	buf       *buffer.Buffer
	cursor    *buffer.Cursor
	viewport  *renderer.Viewport
	undoStack *buffer.UndoStack
	clipboard *clipboard.Clipboard
	filename  string
	modified  bool
	mode      Mode
	language  string
	docMeta   fileio.Meta
	savedID   int

	highlighter *highlight.Highlighter
	hlCache     map[int]hlCacheEntry

	confirmAction     ConfirmAction
	pendingSavePath   string
	confirmReturnMode Mode

	// Selection (logical indices)
	selStart  int
	selEnd    int
	selAnchor int
	selecting bool

	// Search state
	searchQuery   string
	searchMatches []int
	searchCurrent int
	replaceQuery  string
	searchFocus   SearchFocus
	searchIndex   []rune
	searchDirty   bool

	// Palette state
	registry       *command.Registry
	paletteQuery   string
	paletteResults []command.Action
	paletteSel     int

	// File picker state
	filePickerDir   string
	filePickerFiles []string
	filePickerSel   int
	filePickerQuery string
	saveAsQuery     string

	// Recent files
	recentFiles []recentFile

	// Rename state
	renameInput string
	renameError string

	goToLineInput string

	// Error display
	errorMessage string
	errorTime    time.Time

	// Multi-cursor state
	extraCursors []EditorCursor

	// Close request from container (tab/split manager)
	closeRequested bool

	// Config
	config Config

	// Vim mode
	vimState VimState

	// Auto-close
	autoClosed map[int]bool

	// LSP integration
	lspClient        *lsp.Client
	lspNeedsStart    bool
	lspDead          bool
	diagnostics      map[int][]lsp.Diagnostic
	lspVersion       int
	lspChangePending bool
	lspTickScheduled bool
	lspLastSent      string
	lspDiagnosticsMu sync.Mutex

	width  int
	height int

	// Styles
	statusStyle      lipgloss.Style
	confirmStyle     lipgloss.Style
	confirmBtnStyle  lipgloss.Style
	lineNumStyle     lipgloss.Style
	searchStyle      lipgloss.Style
	searchFocusStyle lipgloss.Style
	matchStyle       lipgloss.Style
	currentMatch     lipgloss.Style
	selectionStyle   lipgloss.Style
	paletteStyle     lipgloss.Style
	paletteInput     lipgloss.Style
	paletteActive    lipgloss.Style
	paletteShortcut  lipgloss.Style
	cursorExtraStyle lipgloss.Style
}

// New creates a new editor model.
func New() *Model {
	cfg, err := LoadConfig()
	if err != nil {
		logError(err, "load config")
	}

	m := &Model{
		buf:              buffer.NewBuffer(),
		cursor:           buffer.NewCursor(),
		width:            80,
		height:           24,
		viewport:         renderer.NewViewport(80, 24),
		undoStack:        buffer.NewUndoStack(),
		clipboard:        clipboard.New(),
		mode:             ModeWelcome,
		highlighter:      highlight.NewHighlighter(cfg.Theme),
		selStart:         -1,
		selEnd:           -1,
		selAnchor:        -1,
		registry:         command.NewRegistry(),
		searchFocus:      SearchFocusFind,
		searchDirty:      true,
		config:           cfg,
		statusStyle:      lipgloss.NewStyle().Background(lipgloss.Color("236")).Foreground(lipgloss.Color("252")).Padding(0, 1),
		confirmStyle:     lipgloss.NewStyle().Background(lipgloss.Color("240")).Padding(1, 2),
		confirmBtnStyle:  lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("214")),
		lineNumStyle:     lipgloss.NewStyle().Foreground(lipgloss.Color("243")),
		searchStyle:      lipgloss.NewStyle().Background(lipgloss.Color("240")).Foreground(lipgloss.Color("252")).Padding(0, 1),
		searchFocusStyle: lipgloss.NewStyle().Background(lipgloss.Color("214")).Foreground(lipgloss.Color("0")),
		matchStyle:       lipgloss.NewStyle().Background(lipgloss.Color("58")),
		currentMatch:     lipgloss.NewStyle().Background(lipgloss.Color("214")).Foreground(lipgloss.Color("0")),
		selectionStyle:   lipgloss.NewStyle().Background(lipgloss.Color("240")),
		paletteStyle:     lipgloss.NewStyle().Background(lipgloss.Color("236")).Padding(1, 2),
		paletteInput:     lipgloss.NewStyle().Background(lipgloss.Color("240")).Foreground(lipgloss.Color("15")).Padding(0, 1),
		paletteActive:    lipgloss.NewStyle().Background(lipgloss.Color("214")).Foreground(lipgloss.Color("0")).Padding(0, 1),
		paletteShortcut:  lipgloss.NewStyle().Foreground(lipgloss.Color("243")),
		cursorExtraStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("214")),
	}
	m.registerActions()
	m.loadRecentFiles()
	m.vimState = newVimState()
	return m
}

// NewWithFile creates a new editor model and loads a file if path is provided.
func NewWithFile(path string) (*Model, error) {
	m := New()
	if path == "" {
		return m, nil
	}

	doc, err := fileio.LoadDocument(path)
	if err != nil {
		if errors.Is(err, fileio.ErrBinary) {
			m.showError("Cannot open binary or invalid UTF-8 file")
			m.mode = ModeNormal
			return m, err
		}
		if os.IsNotExist(err) {
			// A nonexistent path opens an empty buffer; saving creates it.
			m.filename = filepath.Clean(path)
			m.language = highlight.DetectLanguage(path)
			m.mode = ModeNormal
			return m, nil
		}
		m.showError(fmt.Sprintf("Open error: %v", err))
		m.mode = ModeNormal
		return m, err
	}

	m.buf = doc.Buffer
	m.docMeta = doc.Meta
	m.filename = filepath.Clean(path)
	m.language = highlight.DetectLanguage(path)
	m.mode = ModeNormal
	m.modified = false
	m.savedID = m.undoStack.CurrentID()
	m.lspNeedsStart = true
	m.addRecentFile(m.filename)
	return m, nil
}

// registerActions populates the command palette actions.
func (m *Model) registerActions() {
	actions := []command.Action{
		{ID: "file.save", Label: "Save", Shortcut: "Ctrl+S"},
		{ID: "file.save-as", Label: "Save As", Shortcut: "F3"},
		{ID: "file.open", Label: "Open File", Shortcut: "Ctrl+O"},
		{ID: "file.quit", Label: "Quit", Shortcut: "Ctrl+Q"},
		{ID: "edit.undo", Label: "Undo", Shortcut: "Ctrl+Z"},
		{ID: "edit.redo", Label: "Redo", Shortcut: "Ctrl+Y"},
		{ID: "edit.cut", Label: "Cut", Shortcut: "Ctrl+X"},
		{ID: "edit.copy", Label: "Copy", Shortcut: "Ctrl+C"},
		{ID: "edit.paste", Label: "Paste", Shortcut: "Ctrl+V"},
		{ID: "edit.select-all", Label: "Select All", Shortcut: "Ctrl+A"},
		{ID: "search.find", Label: "Find", Shortcut: "Ctrl+F"},
		{ID: "search.replace", Label: "Replace", Shortcut: "Ctrl+H"},
		{ID: "search.replace-all", Label: "Replace All", Shortcut: ""},
		{ID: "view.go-line", Label: "Go to Line", Shortcut: "Ctrl+G"},
		{ID: "file.rename", Label: "Rename File", Shortcut: "F2"},
		{ID: "view.toggle-auto-close", Label: "Toggle Auto-Close Brackets", Shortcut: "F4"},
		{ID: "view.toggle-vim-mode", Label: "Toggle Vim Mode", Shortcut: "F5"},
		{ID: "view.next-theme", Label: "Next Theme", Shortcut: "F6"},
		{ID: "view.toggle-word-wrap", Label: "Toggle Word Wrap", Shortcut: "Alt+Z"},
		{ID: "file.toggle-format-on-save", Label: "Toggle Format on Save", Shortcut: ""},
		{ID: "file.toggle-auto-save", Label: "Toggle Auto Save", Shortcut: "F9"},
	}
	for _, a := range actions {
		m.registry.Register(a)
	}
}

func (m *Model) Init() tea.Cmd {
	return m.StartLSPCmd()
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case clearErrorMsg:
		m.errorMessage = ""
		return m, nil

	case lspFlushMsg:
		m.lspTickScheduled = false
		m.flushLSPChange()
		return m, nil

	case lspStartedMsg:
		m.handleLSPStarted(msg)
		return m, nil

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.viewport.Resize(msg.Width, msg.Height-1)
		return m, nil

	case tea.MouseMsg:
		model, cmd := m.handleMouse(msg)
		m.finalizeUpdate()
		return model, m.withLSPStart(cmd)

	case tea.KeyMsg:
		model, cmd := m.handleKey(msg)
		m.finalizeUpdate()
		return model, m.withLSPStart(cmd)
	}

	return m, nil
}

// finalizeUpdate restores the cursor invariants after every input event.
func (m *Model) finalizeUpdate() {
	m.clampCursor()
	m.refreshExtraCursorGapPos()
	m.syncGapToCursor()
	m.modified = m.modifiedNow()
	if m.errorMessage != "" && time.Since(m.errorTime) > 3*time.Second {
		m.errorMessage = ""
	}
}

func (m *Model) withLSPStart(cmd tea.Cmd) tea.Cmd {
	if m.lspNeedsStart && m.filename != "" && m.config.LSPEnabled {
		m.lspNeedsStart = false
		cmd = tea.Batch(cmd, m.StartLSPCmd())
	}
	if m.lspChangePending && !m.lspTickScheduled && m.getLSPClient() != nil {
		m.lspTickScheduled = true
		cmd = tea.Batch(cmd, lspTickCmd())
	}
	return cmd
}

// --- Accessors for tab/split containers ---

// Modified returns whether the buffer has unsaved changes.
func (m *Model) Modified() bool { return m.modified }

// Filename returns the current file path.
func (m *Model) Filename() string { return m.filename }

// CurrentMode returns the current editor mode.
func (m *Model) CurrentMode() Mode { return m.mode }

// Buffer returns the underlying buffer (for external access).
func (m *Model) Buffer() *buffer.Buffer { return m.buf }

// SetFilename sets the filename (used by tab renaming).
func (m *Model) SetFilename(name string) {
	m.filename = name
	m.language = highlight.DetectLanguage(name)
}

// ResetMode forces the editor back to Normal mode (used when switching tabs).
func (m *Model) ResetMode() { m.mode = ModeNormal }

// Save exports the save operation for external callers (e.g. tab container).
func (m *Model) Save() {
	m.save()
}

// AutoSave writes the buffer when the autosave conditions hold. External
// changes are reported on the status bar and never overwritten.
func (m *Model) AutoSave() {
	if m.ShouldAutoSave() {
		m.autoSave()
	}
}

// AddRecentFile records path in the recent-files list.
func (m *Model) AddRecentFile(path string) {
	m.addRecentFile(path)
}

// ShouldAutoSave reports whether an autosave tick should write this editor.
func (m *Model) ShouldAutoSave() bool {
	return m.modified && m.filename != "" && m.mode == ModeNormal && m.config.AutoSaveEnabled
}

// --- Editing core ---

func (m *Model) modifiedNow() bool {
	return m.undoStack.CurrentID() != m.savedID
}

func (m *Model) applyOperation(pos int, oldText, newText string) {
	m.moveGapTo(pos)
	for i := 0; i < len([]rune(oldText)); i++ {
		m.buf.DeleteForward()
	}
	m.buf.InsertString(newText)
}

func (m *Model) pushOperation(pos int, oldText, newText, group string) {
	op := buffer.Operation{Pos: pos, Old: oldText, New: newText}
	if group != "" {
		m.undoStack.PushGroup(op, group)
	} else {
		m.undoStack.Push(op)
	}
}

func (m *Model) insertText(text string) {
	if m.hasSelection() {
		m.replaceSelection(text)
		return
	}
	pos := m.cursorPos()
	m.pushOperation(pos, "", text, "type")
	m.applyOperation(pos, "", text)
	m.setCursorPos(pos + len([]rune(text)))
	m.markTextChanged()
}

func (m *Model) insertTextAtAllCursors(text string, group string) {
	if m.hasSelection() {
		m.replaceSelection(text)
		return
	}
	primaryOld := m.cursorPos()
	extrasOld := make([]int, len(m.extraCursors))
	for i, c := range m.extraCursors {
		extrasOld[i] = m.buf.Index(c.Line, c.Col)
	}
	positions := m.uniqueCursorPositions()
	if len(positions) == 0 {
		return
	}
	if len(positions) == 1 {
		pos := positions[0]
		m.pushOperation(pos, "", text, group)
		m.applyOperation(pos, "", text)
		m.setCursorPos(pos + len([]rune(text)))
		m.markTextChanged()
		return
	}

	inserted := len([]rune(text))
	var ops []buffer.Operation
	for i := len(positions) - 1; i >= 0; i-- {
		pos := positions[i]
		m.applyOperation(pos, "", text)
		ops = append(ops, buffer.Operation{Pos: pos, New: text})
	}
	m.undoStack.PushComposite(ops)

	m.setPrimaryPos(m.mapInsertPosition(primaryOld, positions, inserted))
	for i, old := range extrasOld {
		newPos := m.mapInsertPosition(old, positions, inserted)
		m.extraCursors[i].Line, m.extraCursors[i].Col = m.buf.LineCol(newPos)
	}
	m.dedupeCursors()
	m.markTextChanged()
}

// insertAtAllCursors is the paste-style insert: every active cursor receives
// the text and the whole operation is one undo unit.
func (m *Model) insertAtAllCursors(text string) {
	m.insertTextAtAllCursors(text, "")
}

func (m *Model) mapInsertPosition(pos int, positions []int, inserted int) int {
	count := 0
	for _, p := range positions {
		if p <= pos {
			count++
		}
	}
	return pos + inserted*count
}

func (m *Model) deleteSelection() {
	if !m.hasSelection() {
		return
	}
	start, end := m.normalizedSelection()
	oldText := m.textRange(start, end)
	m.pushOperation(start, oldText, "", "")
	m.applyOperation(start, oldText, "")
	m.clearSelection()
	m.setCursorPos(start)
	m.markTextChanged()
}

func (m *Model) replaceSelection(text string) {
	if !m.hasSelection() {
		m.insertTextAtAllCursors(text, "")
		return
	}
	start, end := m.normalizedSelection()
	oldText := m.textRange(start, end)
	m.pushOperation(start, oldText, text, "")
	m.applyOperation(start, oldText, text)
	m.clearSelection()
	m.setCursorPos(start + len([]rune(text)))
	m.markTextChanged()
}

func (m *Model) backspaceAtAllCursors() {
	if m.hasSelection() {
		m.deleteSelection()
		return
	}
	primaryOld := m.cursorPos()
	extrasOld := make([]int, len(m.extraCursors))
	for i, c := range m.extraCursors {
		extrasOld[i] = m.buf.Index(c.Line, c.Col)
	}
	positions := m.uniqueCursorPositions()

	var ops []buffer.Operation
	var editPositions []int
	for i := len(positions) - 1; i >= 0; i-- {
		p := positions[i]
		if p == 0 {
			continue
		}
		pos := p - 1
		oldText := string(m.buf.RuneAt(pos))
		m.applyOperation(pos, oldText, "")
		ops = append(ops, buffer.Operation{Pos: pos, Old: oldText})
		editPositions = append(editPositions, pos)
	}
	if len(ops) == 0 {
		return
	}
	if len(ops) == 1 {
		m.undoStack.PushGroup(ops[0], "backspace")
	} else {
		m.undoStack.PushComposite(ops)
	}

	m.setPrimaryPos(m.mapDeletePosition(primaryOld, editPositions))
	for i, old := range extrasOld {
		newPos := m.mapDeletePosition(old, editPositions)
		m.extraCursors[i].Line, m.extraCursors[i].Col = m.buf.LineCol(newPos)
	}
	m.dedupeCursors()
	m.markTextChanged()
}

func (m *Model) deleteForwardAtAllCursors() {
	if m.hasSelection() {
		m.deleteSelection()
		return
	}
	primaryOld := m.cursorPos()
	extrasOld := make([]int, len(m.extraCursors))
	for i, c := range m.extraCursors {
		extrasOld[i] = m.buf.Index(c.Line, c.Col)
	}
	positions := m.uniqueCursorPositions()

	var ops []buffer.Operation
	var editPositions []int
	for i := len(positions) - 1; i >= 0; i-- {
		p := positions[i]
		if p >= m.buf.Len() {
			continue
		}
		oldText := string(m.buf.RuneAt(p))
		m.applyOperation(p, oldText, "")
		ops = append(ops, buffer.Operation{Pos: p, Old: oldText})
		editPositions = append(editPositions, p)
	}
	if len(ops) == 0 {
		return
	}
	if len(ops) == 1 {
		m.undoStack.PushGroup(ops[0], "delete")
	} else {
		m.undoStack.PushComposite(ops)
	}

	m.setPrimaryPos(m.mapDeletePosition(primaryOld, editPositions))
	for i, old := range extrasOld {
		newPos := m.mapDeletePosition(old, editPositions)
		m.extraCursors[i].Line, m.extraCursors[i].Col = m.buf.LineCol(newPos)
	}
	m.dedupeCursors()
	m.markTextChanged()
}

// mapDeletePosition maps a cursor position through deletions at editPositions.
func (m *Model) mapDeletePosition(pos int, editPositions []int) int {
	shift := 0
	for _, p := range editPositions {
		if p < pos {
			shift++
		}
	}
	return pos - shift
}

func (m *Model) joinWithPreviousLine() {
	m.backspaceAtAllCursors()
}

func (m *Model) joinWithNextLine() {
	m.deleteForwardAtAllCursors()
}

func (m *Model) markTextChanged() {
	m.invalidateSearchIndex()
	m.modified = m.modifiedNow()
	m.sendDidChange()
}

func (m *Model) undo() {
	ops, ok := m.undoStack.Undo()
	if !ok {
		return
	}
	minPos := m.buf.Len()
	for _, op := range ops {
		m.applyOperation(op.Pos, op.New, op.Old)
		if op.Pos < minPos {
			minPos = op.Pos
		}
	}
	m.clearSelection()
	m.clearExtraCursors()
	m.setCursorPos(minPos)
	m.syncGapToCursor()
	m.afterHistoryChange()
}

func (m *Model) redo() {
	ops, ok := m.undoStack.Redo()
	if !ok {
		return
	}
	minPos := m.buf.Len()
	for _, op := range ops {
		m.applyOperation(op.Pos, op.Old, op.New)
		if op.Pos < minPos {
			minPos = op.Pos
		}
	}
	m.clearSelection()
	m.clearExtraCursors()
	m.setCursorPos(minPos)
	m.syncGapToCursor()
	m.afterHistoryChange()
}

func (m *Model) afterHistoryChange() {
	m.invalidateSearchIndex()
	m.modified = m.modifiedNow()
	m.sendDidChange()
}

func (m *Model) moveGapTo(pos int) {
	if pos < 0 {
		pos = 0
	}
	if pos > m.buf.Len() {
		pos = m.buf.Len()
	}
	current := m.buf.GapPosition()
	if pos > current {
		for i := current; i < pos; i++ {
			m.buf.MoveGapRight()
		}
	} else {
		for i := current; i > pos; i-- {
			m.buf.MoveGapLeft()
		}
	}
}

func (m *Model) syncGapToCursor() {
	m.moveGapTo(m.buf.Index(m.cursor.Line, m.cursor.Col))
}

func (m *Model) cursorPos() int {
	return m.buf.Index(m.cursor.Line, m.cursor.Col)
}

func (m *Model) setCursorPos(pos int) {
	pos = max(0, min(pos, m.buf.Len()))
	m.cursor.Line, m.cursor.Col = m.buf.LineCol(pos)
}

func (m *Model) setPrimaryPos(pos int) {
	m.setCursorPos(pos)
}

func (m *Model) clampCursor() {
	if m.cursor.Line < 0 {
		m.cursor.Line = 0
	}
	if m.cursor.Line >= m.buf.LineCount() {
		m.cursor.Line = m.buf.LineCount() - 1
	}
	m.clampCursorCol()
}

func (m *Model) clampCursorCol() {
	maxCol := len([]rune(m.currentLineText()))
	if m.cursor.Col > maxCol {
		m.cursor.Col = maxCol
	}
	if m.cursor.Col < 0 {
		m.cursor.Col = 0
	}
}

func (m *Model) currentLineText() string {
	return m.buf.Line(m.cursor.Line)
}

func (m *Model) lineText(line int) string {
	if line < 0 || line >= m.buf.LineCount() {
		return ""
	}
	return m.buf.Line(line)
}

func (m *Model) lineNumberWidth() int {
	count := m.buf.LineCount()
	switch {
	case count < 10:
		return 2
	case count < 100:
		return 3
	case count < 1000:
		return 4
	default:
		return 5
	}
}

func (m *Model) textRange(start, end int) string {
	var sb strings.Builder
	for i := start; i < end; i++ {
		sb.WriteRune(m.buf.RuneAt(i))
	}
	return sb.String()
}

// --- Cursor movement ---

func (m *Model) moveCursorUp() {
	if m.cursor.Line > 0 {
		m.cursor.Line--
		m.clampCursorCol()
		m.syncGapToCursor()
		m.ensureCursorVisible()
	}
}

func (m *Model) moveCursorDown() {
	if m.cursor.Line < m.buf.LineCount()-1 {
		m.cursor.Line++
		m.clampCursorCol()
		m.syncGapToCursor()
		m.ensureCursorVisible()
	}
}

func (m *Model) moveCursorLeft() {
	if m.cursor.Col > 0 {
		m.cursor.Col--
	} else if m.cursor.Line > 0 {
		m.cursor.Line--
		m.cursor.Col = len([]rune(m.lineText(m.cursor.Line)))
	}
	m.syncGapToCursor()
	m.ensureCursorVisible()
}

func (m *Model) moveCursorRight() {
	lineLen := len([]rune(m.currentLineText()))
	if m.cursor.Col < lineLen {
		m.cursor.Col++
	} else if m.cursor.Line < m.buf.LineCount()-1 {
		m.cursor.Line++
		m.cursor.Col = 0
	}
	m.syncGapToCursor()
	m.ensureCursorVisible()
}

func (m *Model) moveCursorWordLeft() {
	runes := []rune(m.currentLineText())
	if m.cursor.Col == 0 {
		if m.cursor.Line > 0 {
			m.cursor.Line--
			m.cursor.Col = len([]rune(m.lineText(m.cursor.Line)))
		}
		m.syncGapToCursor()
		m.ensureCursorVisible()
		return
	}
	for m.cursor.Col > 0 && isSpace(runes[m.cursor.Col-1]) {
		m.cursor.Col--
	}
	for m.cursor.Col > 0 && !isSpace(runes[m.cursor.Col-1]) {
		m.cursor.Col--
	}
	m.syncGapToCursor()
	m.ensureCursorVisible()
}

func (m *Model) moveCursorWordRight() {
	runes := []rune(m.currentLineText())
	if m.cursor.Col >= len(runes) {
		if m.cursor.Line < m.buf.LineCount()-1 {
			m.cursor.Line++
			m.cursor.Col = 0
		}
		m.syncGapToCursor()
		m.ensureCursorVisible()
		return
	}
	for m.cursor.Col < len(runes) && !isSpace(runes[m.cursor.Col]) {
		m.cursor.Col++
	}
	for m.cursor.Col < len(runes) && isSpace(runes[m.cursor.Col]) {
		m.cursor.Col++
	}
	m.syncGapToCursor()
	m.ensureCursorVisible()
}

func (m *Model) displayCursorCol() int {
	return render.DisplayCell(m.currentLineText(), m.cursor.Col, tabDisplayWidth)
}

func (m *Model) pageUp() {
	page := max(1, m.viewport.Height())
	m.viewport.ScrollUp(page)
	m.cursor.Line -= page
	if m.cursor.Line < 0 {
		m.cursor.Line = 0
	}
	m.clampCursor()
	m.syncGapToCursor()
	m.ensureCursorVisible()
}

func (m *Model) pageDown() {
	page := max(1, m.viewport.Height())
	m.viewport.ScrollDown(page)
	m.cursor.Line += page
	m.clampCursor()
	m.syncGapToCursor()
	m.ensureCursorVisible()
}

func isSpace(r rune) bool {
	return r == ' ' || r == '\t'
}

// --- Selection ---

func (m *Model) hasSelection() bool {
	return m.selStart >= 0 && m.selEnd >= 0 && m.selStart != m.selEnd
}

func (m *Model) normalizedSelection() (int, int) {
	start, end := m.selStart, m.selEnd
	if start > end {
		start, end = end, start
	}
	return start, end
}

func (m *Model) getSelectedText() string {
	if !m.hasSelection() {
		return ""
	}
	start, end := m.normalizedSelection()
	return m.textRange(start, end)
}

func (m *Model) clearSelection() {
	m.selStart = -1
	m.selEnd = -1
	m.selAnchor = -1
	m.selecting = false
}

func (m *Model) startSelection() {
	if m.selAnchor < 0 {
		m.selAnchor = m.cursorPos()
	}
	if len(m.extraCursors) > 0 {
		m.clearExtraCursors()
	}
}

func (m *Model) updateSelection() {
	if m.selAnchor < 0 {
		m.selAnchor = m.cursorPos()
	}
	pos := m.cursorPos()
	start, end := m.selAnchor, pos
	if start > end {
		start, end = end, start
	}
	m.selStart = start
	m.selEnd = end
}

// --- Recent files ---

func (m *Model) addRecentFile(path string) {
	if path == "" {
		return
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = filepath.Clean(path)
	}
	for i, f := range m.recentFiles {
		if f.Path == abs {
			m.recentFiles = append(m.recentFiles[:i], m.recentFiles[i+1:]...)
			break
		}
	}
	m.recentFiles = append([]recentFile{{Path: abs, OpenedAt: time.Now()}}, m.recentFiles...)
	if len(m.recentFiles) > maxRecentFiles {
		m.recentFiles = m.recentFiles[:maxRecentFiles]
	}
}

func (m *Model) loadRecentFiles() {
	path, err := recentPath()
	if err != nil {
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}

	trimmed := strings.TrimSpace(string(data))
	if strings.HasPrefix(trimmed, "{") {
		var list recentList
		if err := json.Unmarshal(data, &list); err != nil {
			// Invalid JSON is ignored; the editor starts with an empty list.
			return
		}
		for _, f := range list.Files {
			if strings.TrimSpace(f.Path) == "" {
				continue
			}
			m.recentFiles = append(m.recentFiles, f)
			if len(m.recentFiles) >= maxRecentFiles {
				break
			}
		}
		return
	}

	// Legacy newline-separated format.
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if abs, err := filepath.Abs(line); err == nil {
			line = abs
		}
		m.recentFiles = append(m.recentFiles, recentFile{Path: line, OpenedAt: time.Now()})
		if len(m.recentFiles) >= maxRecentFiles {
			break
		}
	}
}

func (m *Model) SaveRecentFiles() {
	if len(m.recentFiles) == 0 {
		return
	}
	path, err := recentPath()
	if err != nil {
		return
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return
	}
	_ = os.Chmod(dir, 0700)
	list := recentList{Version: 1, Files: m.recentFiles}
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return
	}
	tmp, err := os.CreateTemp(dir, ".recent-*.tmp")
	if err != nil {
		return
	}
	tmpName := tmp.Name()
	_ = tmp.Chmod(0600)
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
	}
}

func (m *Model) saveRecentFiles() {
	m.SaveRecentFiles()
}

func recentPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".cmdit", "recent.json"), nil
}

// validateFileName checks for invalid characters in a file name.
func validateFileName(name string) error {
	invalid := []rune{'/', '\\', ':', '*', '?', '"', '<', '>', '|'}
	for _, c := range invalid {
		if strings.ContainsRune(name, c) {
			return fmt.Errorf("invalid character: %c", c)
		}
	}
	return nil
}

// --- Multi-cursor helpers ---

func (m *Model) cursorGapPos(line, col int) int {
	return m.buf.Index(line, col)
}

func (m *Model) refreshExtraCursorGapPos() {
	for i := range m.extraCursors {
		m.extraCursors[i].GapPos = m.cursorGapPos(m.extraCursors[i].Line, m.extraCursors[i].Col)
	}
}

func (m *Model) uniqueCursorPositions() []int {
	m.refreshExtraCursorGapPos()
	seen := map[int]bool{}
	positions := make([]int, 0, len(m.extraCursors)+1)
	add := func(p int) {
		if !seen[p] {
			seen[p] = true
			positions = append(positions, p)
		}
	}
	add(m.cursorPos())
	for _, c := range m.extraCursors {
		add(c.GapPos)
	}
	sort.Ints(positions)
	return positions
}

func (m *Model) sortedCursorPositions() []int {
	return m.uniqueCursorPositions()
}

func (m *Model) allCursors() []EditorCursor {
	m.refreshExtraCursorGapPos()
	all := make([]EditorCursor, 0, len(m.extraCursors)+1)
	all = append(all, EditorCursor{Line: m.cursor.Line, Col: m.cursor.Col, GapPos: m.cursorPos()})
	all = append(all, m.extraCursors...)
	sort.Slice(all, func(i, j int) bool { return all[i].GapPos < all[j].GapPos })
	return all
}

func (m *Model) dedupeCursors() {
	primary := m.cursorPos()
	var kept []EditorCursor
	seen := map[int]bool{primary: true}
	for _, c := range m.extraCursors {
		pos := m.buf.Index(c.Line, c.Col)
		if seen[pos] {
			continue
		}
		seen[pos] = true
		c.GapPos = pos
		kept = append(kept, c)
	}
	m.extraCursors = kept
}

func (m *Model) wordAtCursor() string {
	runes := []rune(m.currentLineText())
	col := min(m.cursor.Col, len(runes))
	start := col
	for start > 0 && isWordChar(runes[start-1]) {
		start--
	}
	end := col
	for end < len(runes) && isWordChar(runes[end]) {
		end++
	}
	if start == end {
		return ""
	}
	return string(runes[start:end])
}

func isWordChar(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_'
}

func indexOfRunes(haystack, needle []rune, start int) int {
	if len(needle) == 0 || start < 0 || start > len(haystack) {
		return -1
	}
	n := len(needle)
	for i := start; i <= len(haystack)-n; i++ {
		match := true
		for j := 0; j < n; j++ {
			if haystack[i+j] != needle[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

func (m *Model) addNextOccurrence() {
	word := m.wordAtCursor()
	if word == "" {
		return
	}
	m.refreshExtraCursorGapPos()
	existing := map[int]bool{m.cursorPos(): true}
	lastPos := m.cursorPos()
	for _, c := range m.extraCursors {
		existing[c.GapPos] = true
		if c.GapPos > lastPos {
			lastPos = c.GapPos
		}
	}

	content := []rune(m.buf.String())
	needle := []rune(word)
	if lastPos+1 >= len(content) {
		return
	}
	idx := indexOfRunes(content, needle, lastPos+1)
	if idx < 0 {
		idx = indexOfRunes(content, needle, 0)
	}
	if idx < 0 || existing[idx] {
		return
	}
	line, col := m.buf.LineCol(idx)
	m.extraCursors = append(m.extraCursors, EditorCursor{Line: line, Col: col, GapPos: idx})
}

func (m *Model) clearExtraCursors() {
	m.extraCursors = nil
}
