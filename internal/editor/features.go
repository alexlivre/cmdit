package editor

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/alexb/cmdit/internal/buffer"
	"github.com/alexb/cmdit/internal/fileio"
	"github.com/alexb/cmdit/internal/highlight"
)

// DocStats summarizes the current document.
type DocStats struct {
	Lines      int
	Words      int
	Chars      int
	Bytes      int
	Selection  int
	LineEnding fileio.LineEnding
	Language   string
}

// Stats returns statistics for the active buffer.
func (m *Model) Stats() DocStats {
	text := m.buf.String()
	words := 0
	inWord := false
	for _, r := range text {
		if unicode.IsSpace(r) {
			inWord = false
		} else if !inWord {
			inWord = true
			words++
		}
	}
	selLen := 0
	if m.hasSelection() {
		s, e := m.selStart, m.selEnd
		if s > e {
			s, e = e, s
		}
		selLen = e - s
	}
	le := m.lineEnding
	if le == "" {
		le = fileio.LineEndingLF
	}
	lang := m.language
	if lang == "" {
		lang = "plaintext"
	}
	return DocStats{
		Lines:      m.buf.LineCount(),
		Words:      words,
		Chars:      m.buf.Len(),
		Bytes:      len(text),
		Selection:  selLen,
		LineEnding: le,
		Language:   lang,
	}
}

// DuplicateLine duplicates the current line directly below and moves the cursor down.
func (m *Model) DuplicateLine() {
	lineIdx := m.cursor.Line
	line := m.lineText(lineIdx)
	lineStart := m.buf.LineStart(lineIdx)
	lineEnd := lineStart + utf8.RuneCountInString(line)

	insertText := "\n" + line
	m.moveGapTo(lineEnd)
	m.undoStack.Push(buffer.Operation{
		Type: "delete",
		Pos:  lineEnd,
		Text: insertText,
	})
	m.buf.InsertString(insertText)
	m.cursor.Line++
	m.clampCursorCol()
	m.syncGapToCursor()
	m.modified = true
	m.viewport.EnsureVisible(m.cursor.Line, m.cursor.Col)
	m.sendDidChange()
}

// DeleteLine removes the current line and records an undo entry.
func (m *Model) DeleteLine() {
	lines := m.buf.Lines()
	if len(lines) == 0 {
		return
	}
	lineIdx := m.cursor.Line
	if lineIdx < 0 || lineIdx >= len(lines) {
		return
	}
	lineStart := m.buf.LineStart(lineIdx)
	delEnd := m.buf.LineStart(lineIdx + 1)
	if lineIdx == len(lines)-1 && lineIdx > 0 {
		// Last line: remove preceding newline too so no dangling empty line remains.
		lineStart--
		delEnd = m.buf.Len()
	}

	var sb strings.Builder
	for i := lineStart; i < delEnd && i < m.buf.Len(); i++ {
		sb.WriteRune(m.buf.RuneAt(i))
	}
	deleted := sb.String()
	if deleted == "" {
		return
	}

	m.undoStack.Push(buffer.Operation{
		Type: "insert",
		Pos:  lineStart,
		Text: deleted,
	})
	m.moveGapTo(lineStart)
	count := utf8.RuneCountInString(deleted)
	for i := 0; i < count && m.buf.GapPosition() < m.buf.Len(); i++ {
		m.buf.DeleteForward()
	}
	m.clearSelection()
	m.clampCursor()
	m.syncGapToCursor()
	m.modified = true
	m.viewport.EnsureVisible(m.cursor.Line, m.cursor.Col)
	m.sendDidChange()
}

// MoveLineUp swaps the current line with the line above it.
func (m *Model) MoveLineUp() {
	if m.cursor.Line <= 0 {
		return
	}
	lines := m.buf.Lines()
	i := m.cursor.Line
	before := m.buf.String()
	lines[i-1], lines[i] = lines[i], lines[i-1]
	after := strings.Join(lines, "\n")

	m.undoStack.PushComposite([]buffer.Operation{
		{Type: "insert", Pos: 0, Text: before},
		{Type: "delete", Pos: 0, Text: after},
	})
	m.buf = buffer.NewBufferFromString(after)
	m.cursor.Line--
	m.clampCursorCol()
	m.syncGapToCursor()
	m.modified = true
	m.viewport.EnsureVisible(m.cursor.Line, m.cursor.Col)
	m.sendDidChange()
}

// MoveLineDown swaps the current line with the line below it.
func (m *Model) MoveLineDown() {
	lines := m.buf.Lines()
	if m.cursor.Line >= len(lines)-1 {
		return
	}
	i := m.cursor.Line
	before := m.buf.String()
	lines[i], lines[i+1] = lines[i+1], lines[i]
	after := strings.Join(lines, "\n")

	m.undoStack.PushComposite([]buffer.Operation{
		{Type: "insert", Pos: 0, Text: before},
		{Type: "delete", Pos: 0, Text: after},
	})
	m.buf = buffer.NewBufferFromString(after)
	m.cursor.Line++
	m.clampCursorCol()
	m.syncGapToCursor()
	m.modified = true
	m.viewport.EnsureVisible(m.cursor.Line, m.cursor.Col)
	m.sendDidChange()
}

// ToggleComment toggles single-line comment markers on the current line (or
// every line spanned by the active selection).
func (m *Model) ToggleComment() {
	prefix := highlight.CommentPrefix(m.language)
	trimmedPrefix := strings.TrimSpace(prefix)
	lines := m.buf.Lines()
	if len(lines) == 0 {
		return
	}

	startLine, endLine := m.cursor.Line, m.cursor.Line
	if m.hasSelection() {
		s, e := m.selStart, m.selEnd
		if s > e {
			s, e = e, s
		}
		startLine, _ = m.buf.LineCol(s)
		endLine, _ = m.buf.LineCol(e)
	}
	if startLine < 0 {
		startLine = 0
	}
	if endLine >= len(lines) {
		endLine = len(lines) - 1
	}

	// Determine whether to uncomment (all non-empty lines already commented).
	allCommented := true
	hasNonEmpty := false
	for i := startLine; i <= endLine; i++ {
		tr := strings.TrimLeft(lines[i], " \t")
		if tr == "" {
			continue
		}
		hasNonEmpty = true
		if !strings.HasPrefix(tr, trimmedPrefix) {
			allCommented = false
			break
		}
	}
	if !hasNonEmpty {
		allCommented = false
	}

	before := m.buf.String()
	for i := startLine; i <= endLine; i++ {
		line := lines[i]
		wsLen := len(line) - len(strings.TrimLeft(line, " \t"))
		ws := line[:wsLen]
		rest := line[wsLen:]
		if rest == "" {
			continue
		}
		if allCommented {
			if strings.HasPrefix(rest, prefix) {
				lines[i] = ws + strings.TrimPrefix(rest, prefix)
			} else if strings.HasPrefix(rest, trimmedPrefix) {
				lines[i] = ws + strings.TrimPrefix(rest, trimmedPrefix)
			}
		} else {
			lines[i] = ws + prefix + rest
		}
	}

	after := strings.Join(lines, "\n")
	if after == before {
		return
	}

	m.undoStack.PushComposite([]buffer.Operation{
		{Type: "insert", Pos: 0, Text: before},
		{Type: "delete", Pos: 0, Text: after},
	})
	m.buf = buffer.NewBufferFromString(after)
	m.clampCursor()
	m.syncGapToCursor()
	m.modified = true
	m.sendDidChange()
}

// ReplaceAll replaces every occurrence of searchQuery with replaceQuery as a
// single undoable composite operation. Returns the number of replacements.
func (m *Model) ReplaceAll() int {
	if m.searchQuery == "" {
		return 0
	}
	m.doSearch()
	if len(m.searchMatches) == 0 {
		return 0
	}

	before := m.buf.String()
	contentRunes := []rune(before)
	queryLen := utf8.RuneCountInString(m.searchQuery)
	replRunes := []rune(m.replaceQuery)

	var out []rune
	pos := 0
	count := 0
	for _, match := range m.searchMatches {
		if match < pos || match+queryLen > len(contentRunes) {
			continue
		}
		out = append(out, contentRunes[pos:match]...)
		out = append(out, replRunes...)
		pos = match + queryLen
		count++
	}
	out = append(out, contentRunes[pos:]...)
	if count == 0 {
		return 0
	}

	after := string(out)
	m.undoStack.PushComposite([]buffer.Operation{
		{Type: "insert", Pos: 0, Text: before},
		{Type: "delete", Pos: 0, Text: after},
	})
	m.buf = buffer.NewBufferFromString(after)
	m.clampCursor()
	m.syncGapToCursor()
	m.modified = true
	m.searchMatches = nil
	m.searchCurrent = 0
	m.sendDidChange()
	m.showError(fmt.Sprintf("Replaced %d occurrence(s)", count))
	return count
}

// ToggleLineEnding switches the active buffer between LF and CRLF line endings.
func (m *Model) ToggleLineEnding() {
	if m.lineEnding == fileio.LineEndingCRLF {
		m.lineEnding = fileio.LineEndingLF
	} else {
		m.lineEnding = fileio.LineEndingCRLF
	}
	m.modified = true
}

// LineEnding returns the active line ending for the current file.
func (m *Model) LineEnding() fileio.LineEnding {
	if m.lineEnding == "" {
		return fileio.LineEndingLF
	}
	return m.lineEnding
}

// FindMatchingBracket returns the (line, col) of the matching bracket if the
// cursor sits on or right before one of () [] {}.
func (m *Model) FindMatchingBracket() (openLine, openCol, closeLine, closeCol int, ok bool) {
	if !m.config.BracketMatch {
		return 0, 0, 0, 0, false
	}
	bufLen := m.buf.Len()
	if bufLen == 0 {
		return 0, 0, 0, 0, false
	}
	pos := m.buf.LineStart(m.cursor.Line) + m.cursor.Col
	check := func(p int) (int, bool) {
		if p < 0 || p >= bufLen {
			return -1, false
		}
		r := m.buf.RuneAt(p)
		switch r {
		case '(', '[', '{':
			target := map[rune]rune{'(': ')', '[': ']', '{': '}'}[r]
			depth := 0
			for i := p; i < bufLen && i-p < 10000; i++ {
				ch := m.buf.RuneAt(i)
				if ch == r {
					depth++
				} else if ch == target {
					depth--
					if depth == 0 {
						return i, true
					}
				}
			}
		case ')', ']', '}':
			target := map[rune]rune{')': '(', ']': '[', '}': '{'}[r]
			depth := 0
			for i := p; i >= 0 && p-i < 10000; i-- {
				ch := m.buf.RuneAt(i)
				if ch == r {
					depth++
				} else if ch == target {
					depth--
					if depth == 0 {
						return i, true
					}
				}
			}
		}
		return -1, false
	}

	if match, found := check(pos); found {
		l1, c1 := m.buf.LineCol(pos)
		l2, c2 := m.buf.LineCol(match)
		return l1, c1, l2, c2, true
	}
	if match, found := check(pos - 1); found {
		l1, c1 := m.buf.LineCol(pos - 1)
		l2, c2 := m.buf.LineCol(match)
		return l1, c1, l2, c2, true
	}
	return 0, 0, 0, 0, false
}

// IndentString returns the indentation string respecting UseSpaces and TabWidth.
func (m *Model) IndentString() string {
	if m.config.UseSpaces {
		return strings.Repeat(" ", m.tabWidth())
	}
	return "\t"
}

// ReadOnly returns whether the open file is read-only.
func (m *Model) ReadOnly() bool { return m.readOnly }

// SetReadOnly sets the read-only flag for the active buffer.
func (m *Model) SetReadOnly(ro bool) { m.readOnly = ro }

// Language returns the detected language name.
func (m *Model) Language() string { return m.language }

// SetTheme sets the active theme directly and persists config.
func (m *Model) SetTheme(name string) {
	m.config.Theme = name
	m.highlighter.SetTheme(name)
	_ = SaveConfig(m.config)
}
