package editor

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/mattn/go-isatty"

	"github.com/alexlivre/cmdit/internal/buffer"
	"github.com/alexlivre/cmdit/internal/clipboard"
	"github.com/alexlivre/cmdit/internal/fileio"
	"github.com/alexlivre/cmdit/internal/highlight"
)

// --- Action execution ---

func (m *Model) executeAction(id string) {
	switch id {
	case "file.save":
		m.save()
	case "file.save-as":
		m.enterSaveAs()
	case "file.open":
		m.enterFilePicker()
	case "file.quit":
		if m.modified {
			m.mode = ModeConfirm
			m.confirmAction = ConfirmQuit
			m.confirmReturnMode = ModeNormal
		} else {
			m.closeRequested = true
		}
	case "edit.undo":
		m.undo()
	case "edit.redo":
		m.redo()
	case "edit.cut":
		m.cut()
	case "edit.copy":
		m.copy()
	case "edit.paste":
		m.paste()
	case "edit.select-all":
		m.selStart = 0
		m.selEnd = m.buf.Len()
		m.selAnchor = 0
	case "search.find":
		m.mode = ModeSearch
		m.searchQuery = ""
		m.searchMatches = nil
		m.searchFocus = SearchFocusFind
	case "search.replace":
		m.mode = ModeReplace
		m.searchQuery = ""
		m.replaceQuery = ""
		m.searchMatches = nil
		m.searchFocus = SearchFocusFind
	case "search.replace-all":
		m.replaceAll()
	case "file.rename":
		m.enterRename()
	case "view.go-line":
		m.enterGoToLine()
	case "view.toggle-auto-close":
		m.config.AutoCloseEnabled = !m.config.AutoCloseEnabled
		if err := SaveConfig(m.config); err != nil {
			logError(err, "save config toggle-auto-close")
		}
	case "view.toggle-vim-mode":
		m.config.VimMode = !m.config.VimMode
		m.vimState = newVimState()
		if err := SaveConfig(m.config); err != nil {
			logError(err, "save config toggle-vim-mode")
		}
	case "view.next-theme":
		themes := []string{"dark", "light", "monokai", "dracula", "solarized-dark"}
		current := m.config.Theme
		for i, t := range themes {
			if t == current {
				m.config.Theme = themes[(i+1)%len(themes)]
				break
			}
		}
		m.highlighter.SetTheme(m.config.Theme)
		if err := SaveConfig(m.config); err != nil {
			logError(err, "save config next-theme")
		}
	case "view.toggle-word-wrap":
		m.config.WordWrap = !m.config.WordWrap
		m.viewport.SetScrollSubRow(0)
		m.ensureCursorVisible()
		if err := SaveConfig(m.config); err != nil {
			logError(err, "save config toggle-word-wrap")
		}
	case "file.toggle-format-on-save":
		m.config.FormatOnSave = !m.config.FormatOnSave
		if err := SaveConfig(m.config); err != nil {
			logError(err, "save config toggle-format-on-save")
		}
	case "file.toggle-auto-save":
		m.config.AutoSaveEnabled = !m.config.AutoSaveEnabled
		if err := SaveConfig(m.config); err != nil {
			logError(err, "save config toggle-auto-save")
		}
	}
}

// --- File operations ---

func (m *Model) save() {
	m.saveTo(m.filename, false, false)
}

func (m *Model) autoSave() {
	m.saveTo(m.filename, false, true)
}

// saveTo writes the buffer to path. On success it updates filename, metadata,
// the save point and recent files. It returns false when the file was not
// written.
func (m *Model) saveTo(path string, overwriteExternal, auto bool) bool {
	if path == "" {
		if !auto {
			m.enterSaveAs()
		}
		return false
	}

	if m.config.FormatOnSave {
		if err := m.applyFormat(); err != nil {
			logError(err, "format on save")
		}
	}

	meta := m.docMeta
	if path != m.filename {
		meta = fileio.Meta{EOL: fileio.LF}
	}
	newMeta, err := fileio.SaveDocument(path, m.buf, meta, fileio.SaveOptions{
		OverwriteExternal: overwriteExternal,
	})
	if err != nil {
		if errors.Is(err, fileio.ErrFileChangedExternally) {
			if auto {
				m.showError("File changed on disk; autosave skipped")
				return false
			}
			m.pendingSavePath = path
			m.confirmReturnMode = ModeNormal
			if m.mode == ModeSaveAs {
				m.confirmReturnMode = ModeSaveAs
			}
			m.mode = ModeConfirm
			m.confirmAction = ConfirmOverwrite
			return false
		}
		m.showError(fmt.Sprintf("Save error: %v", err))
		m.modified = m.modifiedNow()
		return false
	}

	m.filename = path
	m.docMeta = newMeta
	m.language = highlight.DetectLanguage(path)
	m.savedID = m.undoStack.CurrentID()
	m.undoStack.BreakGroup()
	m.modified = false
	m.addRecentFile(path)
	if m.mode == ModeSaveAs {
		m.mode = ModeNormal
	}
	return true
}

// openFile loads path into this editor. On error the current buffer is kept.
func (m *Model) openFile(path string) bool {
	path = filepath.Clean(path)
	doc, err := fileio.LoadDocument(path)
	if err != nil {
		m.showError(fmt.Sprintf("Open error: %v", err))
		return false
	}

	m.StopLSP()
	m.buf = doc.Buffer
	m.docMeta = doc.Meta
	m.filename = path
	m.language = highlight.DetectLanguage(path)
	m.modified = false
	m.undoStack.Clear()
	m.savedID = 0
	m.clearSelection()
	m.clearExtraCursors()
	m.cursor.SetPos(0, 0)
	m.syncGapToCursor()
	m.mode = ModeNormal
	m.invalidateSearchIndex()
	m.addRecentFile(path)
	m.lspNeedsStart = true
	m.lspDead = false
	return true
}

// --- Clipboard ---

func (m *Model) copy() {
	text := m.currentLineText()
	if m.hasSelection() {
		text = m.getSelectedText()
	}
	m.clipboard.Copy(text)
	m.publishToClipboard(text)
}

func (m *Model) cut() {
	if m.hasSelection() {
		m.copy()
		m.deleteSelection()
		return
	}

	lineStart := m.buf.LineStart(m.cursor.Line)
	lineText := m.currentLineText()
	textToDelete := lineText
	if lineStart+len([]rune(lineText)) < m.buf.Len() {
		textToDelete += "\n"
	}
	m.clipboard.Copy(lineText)
	m.publishToClipboard(lineText)
	if textToDelete == "" {
		return
	}
	m.pushOperation(lineStart, textToDelete, "", "")
	m.applyOperation(lineStart, textToDelete, "")
	m.setCursorPos(lineStart)
	m.markTextChanged()
}

func (m *Model) paste() {
	if !m.clipboard.HasText() {
		return
	}
	text := m.clipboard.Paste()
	if m.hasSelection() {
		m.replaceSelection(text)
		return
	}
	m.insertTextAtAllCursors(text, "")
}

func (m *Model) publishToClipboard(text string) {
	if !m.config.Osc52Enabled || text == "" {
		return
	}
	if !isatty.IsTerminal(os.Stderr.Fd()) {
		return
	}
	pub := clipboard.OSC52Publisher{MaxBytes: m.config.Osc52MaxBytes, W: os.Stderr}
	if err := pub.Publish(text); err != nil {
		if errors.Is(err, clipboard.ErrTooLarge) {
			m.showError("copied internally (exceeds OSC52 limit)")
			return
		}
		logError(err, "osc52 publish")
	}
}

// --- Search ---

func (m *Model) invalidateSearchIndex() {
	m.searchIndex = nil
	m.searchDirty = true
	m.searchMatches = nil
	m.searchCurrent = 0
}

func (m *Model) ensureSearchIndex() {
	if !m.searchDirty && m.searchIndex != nil {
		return
	}
	m.searchIndex = []rune(m.buf.String())
	m.searchDirty = false
}

func (m *Model) searchLiveAvailable() bool {
	return m.buf.Len() <= liveSearchRuneLimit
}

func (m *Model) performSearch() {
	m.searchMatches = nil
	m.searchCurrent = 0
	if m.searchQuery == "" {
		return
	}
	m.ensureSearchIndex()

	query := []rune(strings.ToLower(m.searchQuery))
	if len(query) == 0 {
		return
	}
	for i := 0; i+len(query) <= len(m.searchIndex); i++ {
		match := true
		for j := range query {
			if unicode.ToLower(m.searchIndex[i+j]) != query[j] {
				match = false
				break
			}
		}
		if match {
			m.searchMatches = append(m.searchMatches, i)
		}
	}
}

func (m *Model) refreshLiveSearch() {
	if m.searchLiveAvailable() {
		m.performSearch()
	} else {
		m.searchMatches = nil
	}
}

func (m *Model) searchNext(dir int) {
	if len(m.searchMatches) == 0 {
		m.performSearch()
	}
	if len(m.searchMatches) == 0 {
		return
	}
	n := len(m.searchMatches)
	m.searchCurrent = (m.searchCurrent + dir) % n
	if m.searchCurrent < 0 {
		m.searchCurrent += n
	}
	m.navigateToMatch(m.searchCurrent)
}

func (m *Model) navigateToMatch(index int) {
	if index < 0 || index >= len(m.searchMatches) {
		return
	}
	m.searchCurrent = index
	pos := m.searchMatches[index]
	m.undoStack.BreakGroup()
	m.setCursorPos(pos)
	m.syncGapToCursor()
	m.ensureCursorVisible()
}

func (m *Model) replaceCurrent() {
	if m.searchQuery == "" || len(m.searchMatches) == 0 {
		return
	}
	pos := m.searchMatches[m.searchCurrent]
	matchLen := len([]rune(m.searchQuery))
	oldText := m.textRange(pos, pos+matchLen)
	m.pushOperation(pos, oldText, m.replaceQuery, "")
	m.applyOperation(pos, oldText, m.replaceQuery)
	m.setCursorPos(pos + len([]rune(m.replaceQuery)))
	m.markTextChanged()

	m.performSearch()
	next := 0
	for i, p := range m.searchMatches {
		if p >= m.cursorPos() {
			next = i
			break
		}
	}
	if len(m.searchMatches) > 0 {
		m.navigateToMatch(next)
	}
}

func (m *Model) replaceAll() {
	if m.searchQuery == "" {
		return
	}
	m.performSearch()
	if len(m.searchMatches) == 0 {
		return
	}

	matchLen := len([]rune(m.searchQuery))
	var ops []buffer.Operation
	for i := len(m.searchMatches) - 1; i >= 0; i-- {
		pos := m.searchMatches[i]
		oldText := m.textRange(pos, pos+matchLen)
		m.applyOperation(pos, oldText, m.replaceQuery)
		ops = append(ops, buffer.Operation{Pos: pos, Old: oldText, New: m.replaceQuery})
	}
	m.undoStack.PushComposite(ops)
	m.setCursorPos(m.searchMatches[0])
	m.clearSelection()
	m.markTextChanged()
	m.performSearch()
}
