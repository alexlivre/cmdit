package editor

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// VimMode represents the current vim submode.
type VimMode int

const (
	VimNormal VimMode = iota
	VimInsert
	VimVisual
	VimCommand
)

// VimState holds the vim mode state machine.
type VimState struct {
	Mode       VimMode
	Count      string // accumulated digits for count prefix
	CommandBuf string // ":" command buffer
	LastOp     string // for two-key sequences like gg, dd, yy
}

func newVimState() VimState {
	return VimState{Mode: VimNormal}
}

// --- Main dispatcher ---

func (m *Model) dispatchVimKey(msg tea.KeyMsg) tea.Cmd {
	key := msg.String()
	switch m.vimState.Mode {
	case VimNormal:
		return m.vimNormal(key)
	case VimInsert:
		return m.vimInsert(key)
	case VimVisual:
		return m.vimVisual(key)
	case VimCommand:
		return m.vimCommand(key)
	}
	return nil
}

// --- Normal mode ---

func (m *Model) vimNormal(key string) tea.Cmd {
	if len(key) == 1 && key[0] >= '1' && key[0] <= '9' {
		m.vimState.Count += key
		return nil
	}

	if key == "f5" {
		m.executeAction("view.toggle-vim-mode")
		return nil
	}

	count := m.parseVimCount()

	switch key {
	case "h":
		m.vimMoveLeft(count)
	case "j":
		m.vimMoveDown(count)
	case "k":
		m.vimMoveUp(count)
	case "l":
		m.vimMoveRight(count)
	case "w":
		m.vimNextWord(count)
	case "b":
		m.vimPrevWord(count)
	case "0":
		m.cursor.Col = 0
		m.syncGapToCursor()
	case "$":
		m.cursor.Col = len([]rune(m.currentLineText()))
		m.syncGapToCursor()

	case "g":
		if m.vimState.LastOp == "g" {
			m.cursor.SetPos(0, 0)
			m.syncGapToCursor()
			m.vimState.LastOp = ""
		} else {
			m.vimState.LastOp = "g"
			return nil
		}
	case "G":
		lastLine := m.buf.LineCount() - 1
		m.cursor.SetPos(lastLine, len([]rune(m.lineText(lastLine))))
		m.syncGapToCursor()
		m.ensureCursorVisible()

	case "i":
		m.vimState.Mode = VimInsert
	case "I":
		m.cursor.Col = 0
		m.syncGapToCursor()
		m.vimState.Mode = VimInsert
	case "a":
		m.moveCursorRight()
		m.vimState.Mode = VimInsert
	case "A":
		m.cursor.Col = len([]rune(m.currentLineText()))
		m.syncGapToCursor()
		m.vimState.Mode = VimInsert
	case "o":
		m.cursor.Col = len([]rune(m.currentLineText()))
		m.insertAtPrimary("\n", "")
		m.vimState.Mode = VimInsert
		return nil
	case "O":
		m.cursor.Col = 0
		m.insertAtPrimary("\n", "")
		m.cursor.Col = 0
		m.syncGapToCursor()
		m.vimState.Mode = VimInsert
		return nil

	case "x":
		m.vimDeleteChar(count)
	case "d":
		if m.vimState.LastOp == "d" {
			for i := 0; i < count; i++ {
				m.vimDeleteLine()
			}
			m.vimState.LastOp = ""
		} else {
			m.vimState.LastOp = "d"
			return nil
		}

	case "y":
		if m.vimState.LastOp == "y" {
			for i := 0; i < count; i++ {
				m.vimYankLine()
			}
			m.vimState.LastOp = ""
		} else {
			m.vimState.LastOp = "y"
			return nil
		}

	case "p":
		m.vimPasteAfter()
	case "P":
		m.vimPasteBefore()

	case "u":
		m.undo()
	case "ctrl+r":
		m.redo()

	case "/":
		m.mode = ModeSearch

	case ":":
		m.vimState.Mode = VimCommand
		m.vimState.CommandBuf = ""

	case "v":
		m.vimState.Mode = VimVisual
	}

	m.vimState.Count = ""
	return nil
}

// --- Insert mode ---

func (m *Model) vimInsert(key string) tea.Cmd {
	if key == "esc" {
		m.vimState.Mode = VimNormal
	}
	return nil
}

// --- Command mode ---

func (m *Model) vimCommand(key string) tea.Cmd {
	switch key {
	case "esc":
		m.vimState.Mode = VimNormal
		m.vimState.CommandBuf = ""
	case "enter":
		cmd := strings.TrimSpace(m.vimState.CommandBuf)
		m.vimState.Mode = VimNormal
		m.vimState.CommandBuf = ""
		switch cmd {
		case "w":
			m.save()
		case "q":
			if m.modified {
				m.mode = ModeConfirm
				m.confirmAction = ConfirmQuit
				m.confirmReturnMode = ModeNormal
			} else {
				m.closeRequested = true
			}
		case "wq":
			m.save()
			if !m.modified {
				m.closeRequested = true
			}
		case "q!":
			m.closeRequested = true
		}
	case "backspace":
		if len(m.vimState.CommandBuf) > 0 {
			m.vimState.CommandBuf = m.vimState.CommandBuf[:len(m.vimState.CommandBuf)-1]
		}
	default:
		if len(key) == 1 && key[0] >= 32 {
			m.vimState.CommandBuf += key
		}
	}
	return nil
}

// --- Visual mode ---

func (m *Model) vimVisual(key string) tea.Cmd {
	switch key {
	case "esc":
		m.vimState.Mode = VimNormal
		m.clearSelection()
	case "y":
		m.copy()
		m.vimState.Mode = VimNormal
		m.clearSelection()
	case "d":
		m.cut()
		m.vimState.Mode = VimNormal
		m.clearSelection()
	}
	return nil
}

// --- Helpers ---

func (m *Model) parseVimCount() int {
	if m.vimState.Count == "" {
		return 1
	}
	n := 0
	for _, ch := range m.vimState.Count {
		n = n*10 + int(ch-'0')
	}
	if n == 0 {
		return 1
	}
	return n
}

func (m *Model) vimMoveLeft(n int) {
	for i := 0; i < n; i++ {
		m.moveCursorLeft()
	}
}

func (m *Model) vimMoveRight(n int) {
	for i := 0; i < n; i++ {
		m.moveCursorRight()
	}
}

func (m *Model) vimMoveDown(n int) {
	for i := 0; i < n; i++ {
		m.moveCursorDown()
	}
}

func (m *Model) vimMoveUp(n int) {
	for i := 0; i < n; i++ {
		m.moveCursorUp()
	}
}

func (m *Model) vimNextWord(n int) {
	for i := 0; i < n; i++ {
		m.moveCursorWordRight()
	}
}

func (m *Model) vimPrevWord(n int) {
	for i := 0; i < n; i++ {
		m.moveCursorWordLeft()
	}
}

// insertAtPrimary inserts text at the primary cursor only.
func (m *Model) insertAtPrimary(text, group string) {
	pos := m.cursorPos()
	m.pushOperation(pos, "", text, group)
	m.applyOperation(pos, "", text)
	m.setCursorPos(pos + len([]rune(text)))
	m.markTextChanged()
}

func (m *Model) vimDeleteChar(n int) {
	pos := m.cursorPos()
	var oldText strings.Builder
	for i := 0; i < n && pos+i < m.buf.Len(); i++ {
		oldText.WriteRune(m.buf.RuneAt(pos + i))
	}
	if oldText.Len() == 0 {
		return
	}
	m.pushOperation(pos, oldText.String(), "", "")
	m.applyOperation(pos, oldText.String(), "")
	m.setCursorPos(pos)
	m.clampCursor()
	m.syncGapToCursor()
	m.markTextChanged()
}

func (m *Model) vimDeleteLine() {
	lineStart := m.buf.LineStart(m.cursor.Line)
	lineText := m.currentLineText()
	textToDelete := lineText
	if lineStart+len([]rune(lineText)) < m.buf.Len() {
		textToDelete += "\n"
	}
	if textToDelete == "" {
		return
	}
	m.pushOperation(lineStart, textToDelete, "", "")
	m.applyOperation(lineStart, textToDelete, "")
	m.setCursorPos(lineStart)
	m.clampCursor()
	m.syncGapToCursor()
	m.markTextChanged()
	m.ensureCursorVisible()
}

func (m *Model) vimYankLine() {
	text := m.currentLineText() + "\n"
	m.clipboard.Copy(text)
	m.publishToClipboard(text)
}

func (m *Model) vimPasteAfter() {
	if !m.clipboard.HasText() {
		return
	}
	text := m.clipboard.Paste()
	if m.cursor.Col < len([]rune(m.currentLineText())) {
		m.cursor.Col++
		m.syncGapToCursor()
	}
	m.insertAtPrimary(text, "")
}

func (m *Model) vimPasteBefore() {
	if !m.clipboard.HasText() {
		return
	}
	m.insertAtPrimary(m.clipboard.Paste(), "")
}
