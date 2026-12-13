package editor

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/alexlivre/cmdit/internal/fileio"
	"github.com/alexlivre/cmdit/internal/highlight"
	"github.com/alexlivre/cmdit/internal/render"
)

// --- Main key handler ---

func (m *Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Vim mode: intercept ALL keys when vim mode is on.
	if m.config.VimMode {
		if m.vimState.Mode == VimInsert {
			switch msg.String() {
			case "esc":
				m.vimState.Mode = VimNormal
				if m.cursor.Col > 0 {
					m.cursor.Col--
					m.syncGapToCursor()
				}
				return m, nil
			}
			// Fall through to normal key handling for insert mode typing.
		} else {
			return m, m.dispatchVimKey(msg)
		}
	}

	// Custom keybindings: only modifier combinations or F1-F12 may override.
	if len(m.config.Keybindings) > 0 {
		keyStr := msg.String()
		if actionID, ok := m.config.Keybindings[keyStr]; ok {
			if isAllowedKeybinding(keyStr) {
				m.undoStack.BreakGroup()
				m.executeAction(actionID)
				return m, nil
			}
			logError(fmt.Errorf("ignored unsafe keybinding %q", keyStr), "keybindings")
		}
	}

	switch m.mode {
	case ModeWelcome:
		return m.handleWelcomeKey(msg)
	case ModePalette:
		return m.handlePaletteKey(msg)
	case ModeFilePicker:
		return m.handleFilePickerKey(msg)
	case ModeSaveAs:
		return m.handleSaveAsKey(msg)
	case ModeRename:
		return m.handleRenameKey(msg)
	case ModeGoToLine:
		return m.handleGoToLineKey(msg)
	case ModeSearch, ModeReplace:
		return m.handleSearchKey(msg)
	case ModeConfirm:
		return m.handleConfirmKey(msg)
	}

	switch msg.String() {
	case "ctrl+p":
		m.undoStack.BreakGroup()
		m.enterPalette()
		return m, nil

	case "ctrl+o":
		m.undoStack.BreakGroup()
		m.enterFilePicker()
		return m, nil

	case "f2":
		m.enterRename()
		return m, nil
	case "f3":
		m.enterSaveAs()
		return m, nil

	case "f4":
		m.executeAction("view.toggle-auto-close")
		return m, nil
	case "f5":
		m.executeAction("view.toggle-vim-mode")
		return m, nil
	case "f6":
		m.executeAction("view.next-theme")
		return m, nil
	case "f9":
		m.executeAction("file.toggle-auto-save")
		return m, nil
	case "alt+z":
		m.executeAction("view.toggle-word-wrap")
		return m, nil

	case "ctrl+q":
		if m.modified {
			m.mode = ModeConfirm
			m.confirmAction = ConfirmQuit
			m.confirmReturnMode = ModeNormal
			return m, nil
		}
		return m, tea.Quit

	case "ctrl+s":
		m.save()
		return m, nil

	case "ctrl+z":
		m.undo()
		return m, nil
	case "ctrl+y":
		m.redo()
		return m, nil

	case "ctrl+c":
		m.undoStack.BreakGroup()
		m.copy()
		return m, nil
	case "ctrl+x":
		m.undoStack.BreakGroup()
		m.cut()
		return m, nil
	case "ctrl+v":
		m.undoStack.BreakGroup()
		m.paste()
		return m, nil

	case "ctrl+a":
		m.undoStack.BreakGroup()
		m.selAnchor = 0
		m.selStart = 0
		m.selEnd = m.buf.Len()
		return m, nil

	case "ctrl+f":
		m.undoStack.BreakGroup()
		m.mode = ModeSearch
		m.searchQuery = ""
		m.searchMatches = nil
		m.searchFocus = SearchFocusFind
		return m, nil

	case "ctrl+h":
		m.undoStack.BreakGroup()
		m.mode = ModeReplace
		m.searchQuery = ""
		m.replaceQuery = ""
		m.searchMatches = nil
		m.searchFocus = SearchFocusFind
		return m, nil

	case "ctrl+g":
		m.enterGoToLine()
		return m, nil

	case "ctrl+d":
		m.undoStack.BreakGroup()
		m.addNextOccurrence()
		return m, nil

	case "esc":
		if len(m.extraCursors) > 0 {
			m.clearExtraCursors()
			return m, nil
		}
		m.clearSelection()
		return m, nil

	case "backspace":
		m.backspaceAtAllCursors()
		return m, nil

	case "delete":
		m.deleteForwardAtAllCursors()
		return m, nil

	case "enter":
		m.insertTextAtAllCursors("\n", "")
		return m, nil

	case "tab":
		m.insertTextAtAllCursors("    ", "")
		return m, nil

	case "up":
		m.finishSelectionMove()
		m.moveCursorUp()
		return m, nil
	case "down":
		m.finishSelectionMove()
		m.moveCursorDown()
		return m, nil
	case "left":
		m.finishSelectionMove()
		m.moveCursorLeft()
		return m, nil
	case "right":
		m.finishSelectionMove()
		m.moveCursorRight()
		return m, nil

	case "shift+up":
		m.beginShiftSelection()
		m.moveCursorUp()
		m.updateSelection()
		return m, nil
	case "shift+down":
		m.beginShiftSelection()
		m.moveCursorDown()
		m.updateSelection()
		return m, nil
	case "shift+left":
		m.beginShiftSelection()
		m.moveCursorLeft()
		m.updateSelection()
		return m, nil
	case "shift+right":
		m.beginShiftSelection()
		m.moveCursorRight()
		m.updateSelection()
		return m, nil

	case "home":
		m.finishSelectionMove()
		m.cursor.Col = 0
		m.syncGapToCursor()
		m.ensureCursorVisible()
		return m, nil
	case "end":
		m.finishSelectionMove()
		m.cursor.Col = len([]rune(m.currentLineText()))
		m.syncGapToCursor()
		m.ensureCursorVisible()
		return m, nil
	case "shift+home":
		m.beginShiftSelection()
		m.cursor.Col = 0
		m.syncGapToCursor()
		m.updateSelection()
		return m, nil
	case "shift+end":
		m.beginShiftSelection()
		m.cursor.Col = len([]rune(m.currentLineText()))
		m.syncGapToCursor()
		m.updateSelection()
		return m, nil

	case "ctrl+home":
		m.finishSelectionMove()
		m.cursor.SetPos(0, 0)
		m.syncGapToCursor()
		m.ensureCursorVisible()
		return m, nil
	case "ctrl+end":
		m.finishSelectionMove()
		lastLine := m.buf.LineCount() - 1
		m.cursor.SetPos(lastLine, len([]rune(m.lineText(lastLine))))
		m.syncGapToCursor()
		m.ensureCursorVisible()
		return m, nil
	case "ctrl+left":
		m.finishSelectionMove()
		m.moveCursorWordLeft()
		return m, nil
	case "ctrl+right":
		m.finishSelectionMove()
		m.moveCursorWordRight()
		return m, nil

	case "pgup", "pageup":
		m.finishSelectionMove()
		m.pageUp()
		return m, nil

	case "pgdown", "pagedown":
		m.finishSelectionMove()
		m.pageDown()
		return m, nil

	default:
		if len(msg.Runes) > 0 && msg.Runes[0] >= 32 {
			m.handleRune(msg.Runes)
		}
		return m, nil
	}
}

func (m *Model) finishSelectionMove() {
	m.undoStack.BreakGroup()
	m.clearSelection()
}

func (m *Model) beginShiftSelection() {
	m.undoStack.BreakGroup()
	m.startSelection()
}

func (m *Model) handleRune(runes []rune) {
	ch := runes[0]
	if m.config.AutoCloseEnabled {
		if m.handleSmartSkip(ch) {
			return
		}
		if _, ok := shouldAutoClose(ch); ok {
			m.handleAutoClose(ch)
			return
		}
	}
	m.insertTextAtAllCursors(string(runes), "type")
}

func trimLastRune(s string) string {
	runes := []rune(s)
	if len(runes) == 0 {
		return s
	}
	return string(runes[:len(runes)-1])
}

// isAllowedKeybinding accepts only ctrl/alt combinations and F1-F12.
func isAllowedKeybinding(key string) bool {
	if strings.HasPrefix(key, "ctrl+") || strings.HasPrefix(key, "alt+") {
		return true
	}
	if len(key) >= 2 && key[0] == 'f' {
		n, err := strconv.Atoi(key[1:])
		return err == nil && n >= 1 && n <= 12
	}
	return false
}

// --- Search input handling ---

func (m *Model) handleSearchKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = ModeNormal
		m.searchMatches = nil
		m.searchFocus = SearchFocusFind
		m.undoStack.BreakGroup()
		return m, nil

	case "tab":
		if m.mode == ModeReplace {
			if m.searchFocus == SearchFocusFind {
				m.searchFocus = SearchFocusReplace
			} else {
				m.searchFocus = SearchFocusFind
			}
		}
		if !m.searchLiveAvailable() && len(m.searchMatches) == 0 && m.searchQuery != "" {
			m.performSearch()
		}
		return m, nil

	case "enter":
		if m.mode == ModeSearch || m.searchFocus == SearchFocusFind {
			if len(m.searchMatches) == 0 {
				m.performSearch()
			}
			m.searchNext(1)
			return m, nil
		}
		if len(m.searchMatches) == 0 {
			m.performSearch()
		}
		m.replaceCurrent()
		return m, nil

	case "up":
		if len(m.searchMatches) == 0 {
			m.performSearch()
		}
		m.searchNext(-1)
		return m, nil

	case "down":
		if len(m.searchMatches) == 0 {
			m.performSearch()
		}
		m.searchNext(1)
		return m, nil

	case "backspace":
		if m.mode == ModeReplace && m.searchFocus == SearchFocusReplace {
			if m.replaceQuery != "" {
				m.replaceQuery = trimLastRune(m.replaceQuery)
			}
		} else if m.searchQuery != "" {
			m.searchQuery = trimLastRune(m.searchQuery)
			m.refreshLiveSearch()
		}
		return m, nil

	default:
		if len(msg.Runes) > 0 && msg.Runes[0] >= 32 {
			if m.mode == ModeReplace && m.searchFocus == SearchFocusReplace {
				m.replaceQuery += string(msg.Runes)
			} else {
				m.searchQuery += string(msg.Runes)
				m.refreshLiveSearch()
			}
		}
		return m, nil
	}
}

// --- Welcome key handler ---

func (m *Model) handleWelcomeKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+q":
		return m, tea.Quit
	case "ctrl+o":
		m.enterFilePicker()
		return m, nil
	case "enter":
		m.mode = ModeNormal
		return m, nil
	default:
		if len(msg.Runes) > 0 && msg.Runes[0] >= '1' && msg.Runes[0] <= '5' {
			idx := int(msg.Runes[0] - '1')
			if idx < len(m.recentFiles) {
				m.openFile(m.recentFiles[idx].Path)
			}
			return m, nil
		}
		if len(msg.Runes) > 0 && msg.Runes[0] >= 32 {
			m.mode = ModeNormal
			m.handleRune(msg.Runes)
			return m, nil
		}
	}
	return m, nil
}

// --- Palette key handler ---

func (m *Model) enterPalette() {
	m.mode = ModePalette
	m.paletteQuery = ""
	m.paletteResult()
	m.paletteSel = 0
}

func (m *Model) handlePaletteKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = ModeNormal
		return m, nil

	case "enter":
		if m.paletteSel >= 0 && m.paletteSel < len(m.paletteResults) {
			action := m.paletteResults[m.paletteSel]
			m.mode = ModeNormal
			m.executeAction(action.ID)
		}
		return m, nil

	case "up":
		if len(m.paletteResults) == 0 {
			return m, nil
		}
		m.paletteSel--
		if m.paletteSel < 0 {
			m.paletteSel = len(m.paletteResults) - 1
		}

	case "down":
		if len(m.paletteResults) == 0 {
			return m, nil
		}
		m.paletteSel++
		if m.paletteSel >= len(m.paletteResults) {
			m.paletteSel = 0
		}

	case "backspace":
		if len(m.paletteQuery) > 0 {
			m.paletteQuery = trimLastRune(m.paletteQuery)
			m.paletteResult()
			m.paletteSel = 0
		}

	default:
		if len(msg.Runes) > 0 && msg.Runes[0] >= 32 {
			m.paletteQuery += string(msg.Runes)
			m.paletteResult()
			m.paletteSel = 0
		}
	}
	return m, nil
}

func (m *Model) paletteResult() {
	m.paletteResults = m.registry.Filter(m.paletteQuery)
}

// --- File Picker key handler ---

func (m *Model) enterFilePicker() {
	m.mode = ModeFilePicker
	m.filePickerDir = "."
	m.filePickerQuery = ""
	m.loadDirectory()
	m.filePickerSel = 0
}

func (m *Model) loadDirectory() {
	entries, err := os.ReadDir(m.filePickerDir)
	if err != nil {
		m.filePickerFiles = nil
		return
	}

	query := strings.ToLower(m.filePickerQuery)
	var dirs, files []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() {
			if query == "" || strings.Contains(strings.ToLower(name), query) {
				dirs = append(dirs, name+"/")
			}
		} else if query == "" || strings.Contains(strings.ToLower(name), query) {
			files = append(files, name)
		}
	}
	sort.Strings(dirs)
	sort.Strings(files)

	m.filePickerFiles = nil
	abs, err := filepath.Abs(m.filePickerDir)
	if err == nil && filepath.Dir(abs) != abs {
		m.filePickerFiles = append(m.filePickerFiles, "../")
	}
	m.filePickerFiles = append(m.filePickerFiles, dirs...)
	m.filePickerFiles = append(m.filePickerFiles, files...)
}

func (m *Model) handleFilePickerKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = ModeNormal
		if m.buf.Len() == 0 && m.filename == "" {
			m.mode = ModeWelcome
		}
		return m, nil

	case "enter":
		if m.filePickerSel >= 0 && m.filePickerSel < len(m.filePickerFiles) {
			name := m.filePickerFiles[m.filePickerSel]
			if name == "../" {
				m.filePickerDir = filepath.Dir(m.filePickerDir)
				m.filePickerSel = 0
				m.loadDirectory()
				return m, nil
			}
			fullPath := filepath.Join(m.filePickerDir, strings.TrimSuffix(name, "/"))
			info, err := os.Stat(fullPath)
			if err == nil && info.IsDir() {
				m.filePickerDir = fullPath
				m.filePickerSel = 0
				m.loadDirectory()
				return m, nil
			}
			if m.openFile(fullPath) {
				m.mode = ModeNormal
			}
		}
		return m, nil

	case "up":
		if len(m.filePickerFiles) == 0 {
			return m, nil
		}
		m.filePickerSel--
		if m.filePickerSel < 0 {
			m.filePickerSel = len(m.filePickerFiles) - 1
		}

	case "down":
		if len(m.filePickerFiles) == 0 {
			return m, nil
		}
		m.filePickerSel++
		if m.filePickerSel >= len(m.filePickerFiles) {
			m.filePickerSel = 0
		}

	case "backspace":
		if len(m.filePickerQuery) > 0 {
			m.filePickerQuery = trimLastRune(m.filePickerQuery)
			m.loadDirectory()
			m.filePickerSel = 0
		}

	default:
		if len(msg.Runes) > 0 && msg.Runes[0] >= 32 {
			m.filePickerQuery += string(msg.Runes)
			m.loadDirectory()
			m.filePickerSel = 0
		}
	}
	return m, nil
}

// --- Save As key handler ---

func (m *Model) enterSaveAs() {
	m.mode = ModeSaveAs
	m.saveAsQuery = m.filename
}

func (m *Model) handleSaveAsKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = ModeNormal
		return m, nil

	case "enter":
		target := strings.TrimSpace(m.saveAsQuery)
		if target == "" {
			return m, nil
		}
		if m.saveTo(target, false, false) {
			m.mode = ModeNormal
		}
		return m, nil

	case "backspace":
		if len(m.saveAsQuery) > 0 {
			m.saveAsQuery = trimLastRune(m.saveAsQuery)
		}

	default:
		if len(msg.Runes) > 0 && msg.Runes[0] >= 32 {
			m.saveAsQuery += string(msg.Runes)
		}
	}
	return m, nil
}

// --- Rename key handler ---

func (m *Model) enterRename() {
	if m.filename == "" {
		m.showError("No file to rename. Save first (Ctrl+S).")
		return
	}
	m.mode = ModeRename
	m.renameInput = filepath.Base(m.filename)
	m.renameError = ""
}

func (m *Model) handleRenameKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = ModeNormal
		m.renameError = ""
		return m, nil

	case "enter":
		return m.confirmRename()

	case "backspace":
		if len(m.renameInput) > 0 {
			m.renameInput = trimLastRune(m.renameInput)
			m.renameError = ""
		}

	default:
		if len(msg.Runes) > 0 && msg.Runes[0] >= 32 {
			m.renameInput += string(msg.Runes)
			m.renameError = ""
		}
	}
	return m, nil
}

func (m *Model) confirmRename() (tea.Model, tea.Cmd) {
	newName := strings.TrimSpace(m.renameInput)
	oldPath := m.filename

	if newName == "" {
		m.renameError = "Name cannot be empty."
		return m, nil
	}
	if newName == filepath.Base(oldPath) {
		m.mode = ModeNormal
		m.renameError = ""
		return m, nil
	}
	if err := validateFileName(newName); err != nil {
		m.renameError = err.Error()
		return m, nil
	}

	if m.modified {
		m.save()
		if m.mode == ModeConfirm || m.modified {
			m.renameError = "Error saving before rename."
			return m, nil
		}
	}

	dir := filepath.Dir(oldPath)
	newPath := filepath.Join(dir, newName)

	if _, err := os.Stat(newPath); err == nil {
		m.renameError = fmt.Sprintf("File already exists: %s", newName)
		return m, nil
	}

	if err := fileio.Rename(oldPath, newPath); err != nil {
		m.renameError = fmt.Sprintf("Error renaming: %v", err)
		return m, nil
	}

	m.filename = newPath
	m.language = highlight.DetectLanguage(newPath)
	m.mode = ModeNormal
	m.renameError = ""
	m.addRecentFile(newPath)
	return m, nil
}

func (m *Model) enterGoToLine() {
	m.undoStack.BreakGroup()
	m.mode = ModeGoToLine
	m.goToLineInput = ""
}

func (m *Model) handleGoToLineKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = ModeNormal
		return m, nil
	case "enter":
		if m.goToLineInput == "" {
			m.mode = ModeNormal
			return m, nil
		}
		num, err := strconv.Atoi(m.goToLineInput)
		if err != nil || num < 1 || num > m.buf.LineCount() {
			return m, m.showError("Invalid line number")
		}
		m.cursor.SetPos(num-1, 0)
		m.clampCursor()
		m.syncGapToCursor()
		m.ensureCursorVisible()
		m.mode = ModeNormal
		return m, nil
	case "backspace":
		if len(m.goToLineInput) > 0 {
			m.goToLineInput = trimLastRune(m.goToLineInput)
		}
	default:
		if len(msg.Runes) > 0 && msg.Runes[0] >= '0' && msg.Runes[0] <= '9' {
			m.goToLineInput += string(msg.Runes)
		}
	}
	return m, nil
}

// --- Confirmation dialog ---

func (m *Model) handleConfirmKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	switch m.confirmAction {
	case ConfirmOverwrite:
		switch key {
		case "y", "Y":
			path := m.pendingSavePath
			returnMode := m.confirmReturnMode
			m.mode = returnMode
			if m.saveTo(path, true, false) {
				m.mode = ModeNormal
			} else if m.mode != ModeConfirm {
				m.mode = returnMode
			}
			return m, nil
		case "n", "N", "esc", "c", "C":
			m.mode = m.confirmReturnMode
			return m, nil
		}
		return m, nil

	case ConfirmQuit:
		switch key {
		case "s", "S":
			m.save()
			if !m.modified && m.confirmAction == ConfirmQuit {
				return m, tea.Quit
			}
			return m, nil
		case "d", "D", "n", "N":
			return m, tea.Quit
		case "c", "C", "esc":
			m.mode = ModeNormal
			return m, nil
		}
		return m, nil

	default: // ConfirmCloseTab
		switch key {
		case "s", "S":
			m.save()
			if !m.modified && m.confirmAction == ConfirmCloseTab {
				m.closeRequested = true
				m.mode = ModeNormal
			}
			return m, nil
		case "d", "D", "n", "N":
			m.closeRequested = true
			m.mode = ModeNormal
			return m, nil
		case "c", "C", "esc":
			m.mode = ModeNormal
			return m, nil
		}
		return m, nil
	}
}

// --- Mouse handler ---

func (m *Model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	switch {
	case msg.Button == tea.MouseButtonWheelUp && msg.Action == tea.MouseActionPress:
		m.viewport.ScrollUp(3)
		return m, nil

	case msg.Button == tea.MouseButtonWheelDown && msg.Action == tea.MouseActionPress:
		m.viewport.ScrollDown(3)
		return m, nil

	case msg.Button == tea.MouseButtonLeft && msg.Action == tea.MouseActionPress:
		m.undoStack.BreakGroup()
		_, pos := m.mousePosition(msg)
		if msg.Shift && (m.hasSelection() || m.selAnchor >= 0) {
			anchor := m.selAnchor
			if m.hasSelection() {
				start, end := m.normalizedSelection()
				if m.cursorPos() == start {
					anchor = end
				} else {
					anchor = start
				}
			}
			if anchor < 0 {
				anchor = m.cursorPos()
			}
			m.selAnchor = anchor
			m.setCursorPos(pos)
			m.syncGapToCursor()
			m.updateSelection()
		} else {
			m.clearExtraCursors()
			m.setCursorPos(pos)
			m.syncGapToCursor()
			m.selAnchor = pos
			m.selStart = pos
			m.selEnd = pos
			m.selecting = true
		}
		return m, nil

	case msg.Button == tea.MouseButtonLeft && msg.Action == tea.MouseActionMotion && m.selecting:
		_, pos := m.mousePosition(msg)
		m.setCursorPos(pos)
		m.syncGapToCursor()
		m.updateSelection()
		return m, nil

	case msg.Button == tea.MouseButtonLeft && msg.Action == tea.MouseActionRelease:
		m.selecting = false
		if m.selStart == m.selEnd {
			m.clearSelection()
		}
		return m, nil
	}
	return m, nil
}

func (m *Model) mousePosition(msg tea.MouseMsg) (line, pos int) {
	line = m.viewport.ScrollY() + msg.Y
	if line < 0 {
		line = 0
	}
	if line >= m.buf.LineCount() {
		line = m.buf.LineCount() - 1
	}
	lineNumWidth := m.lineNumberWidth()
	cell := msg.X - lineNumWidth - 1 + m.viewport.ScrollX()
	if cell < 0 {
		cell = 0
	}
	col := render.RuneIndexAt(m.buf.Line(line), cell, tabDisplayWidth)
	pos = m.buf.Index(line, col)
	return line, pos
}

// --- Auto-close ---

func (m *Model) handleAutoClose(openChar rune) {
	closer, ok := shouldAutoClose(openChar)
	if !ok {
		return
	}
	pair := string(openChar) + string(closer)

	if m.hasSelection() {
		start, _ := m.normalizedSelection()
		m.replaceSelection(pair)
		m.markAutoClosed(start)
		m.setCursorPos(start + 1)
		m.syncGapToCursor()
		return
	}

	positions := m.uniqueCursorPositions()
	if len(positions) == 0 {
		return
	}
	m.insertTextAtAllCursors(pair, "")
	for _, pos := range positions {
		m.markAutoClosed(pos)
	}

	// insertTextAtAllCursors leaves each cursor after the pair; place it between.
	m.setCursorPos(m.cursorPos() - 1)
	for i := range m.extraCursors {
		pos := m.buf.Index(m.extraCursors[i].Line, m.extraCursors[i].Col)
		m.extraCursors[i].Line, m.extraCursors[i].Col = m.buf.LineCol(pos - 1)
	}
	m.syncGapToCursor()
}

// handleSmartSkip moves over an auto-closed closing rune instead of typing it.
func (m *Model) handleSmartSkip(char rune) bool {
	pos := m.cursorPos()
	if m.buf.RuneAt(pos) == char && m.isAutoClosed(pos-1) {
		m.setCursorPos(pos + 1)
		m.syncGapToCursor()
		m.undoStack.BreakGroup()
		return true
	}
	return false
}
