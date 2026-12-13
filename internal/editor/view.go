package editor

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/alexlivre/cmdit/internal/highlight"
	"github.com/alexlivre/cmdit/internal/render"
)

type hlCacheEntry struct {
	text  string
	lang  string
	theme string
	segs  []highlight.StyledSegment
}

// View renders the editor UI.
func (m *Model) View() string {
	switch m.mode {
	case ModeWelcome:
		return m.renderWelcome()
	case ModePalette:
		return m.renderPalette()
	case ModeFilePicker:
		return m.renderFilePicker()
	case ModeSaveAs:
		return m.renderSaveAs()
	case ModeConfirm:
		return m.renderConfirm()
	case ModeGoToLine:
		return m.renderGoToLine()
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		m.renderContent(),
		m.renderStatus(),
	)
}

func (m *Model) barLines() int {
	n := 0
	if m.mode == ModeSearch || m.mode == ModeReplace {
		n++
	}
	if m.mode == ModeRename {
		n++
	}
	return n
}

func (m *Model) contentHeight() int {
	h := m.viewport.Height() - m.barLines()
	if h < 1 {
		h = 1
	}
	return h
}

func (m *Model) textWidth() int {
	width := m.viewport.Width() - m.lineNumberWidth() - 1
	if width < 5 {
		width = 5
	}
	return width
}

// renderContent renders the visible buffer rows plus any input bar.
func (m *Model) renderContent() string {
	var parts []string
	if m.mode == ModeSearch || m.mode == ModeReplace {
		parts = append(parts, m.renderSearchBar())
	}
	if m.mode == ModeRename {
		parts = append(parts, m.renderRenameBar())
	}

	width := m.viewport.Width()
	if width < 1 {
		width = 1
	}
	height := m.contentHeight()
	textWidth := m.textWidth()
	lineNumWidth := m.lineNumberWidth()

	start := m.viewport.ScrollY()
	if start < 0 {
		start = 0
	}
	if start >= m.buf.LineCount() {
		start = m.buf.LineCount() - 1
	}
	sub := 0
	if m.config.WordWrap {
		sub = m.viewport.ScrollSubRow()
	}

	rows := make([]string, 0, height)
	for i := start; i < m.buf.LineCount() && len(rows) < height; i++ {
		line := m.styledLine(i)
		var bands [][2]int
		if m.config.WordWrap {
			bands = render.Wrap(line.WrapText(), textWidth)
		} else {
			left := m.viewport.ScrollX()
			bands = [][2]int{{left, left + textWidth}}
		}

		for bi, band := range bands {
			if i == start && bi < sub {
				continue
			}
			if len(rows) >= height {
				break
			}

			left := band[0]
			if !m.config.WordWrap {
				left = m.viewport.ScrollX()
			}
			window := line.RenderWindow(left, left+textWidth)

			prefix := render.Blank(lineNumWidth + 1)
			if bi == 0 {
				prefix = m.lineNumStyle.Render(fmt.Sprintf("%*d ", lineNumWidth, i+1))
			}
			rows = append(rows, render.Fit(prefix+window, width))
		}
	}

	blank := render.Blank(width)
	for len(rows) < height {
		rows = append(rows, blank)
	}

	parts = append(parts, strings.Join(rows, "\n"))
	return strings.Join(parts, "\n")
}

// styledLine builds one buffer line with syntax, selection and search overlays.
func (m *Model) styledLine(line int) render.Line {
	raw := m.buf.Line(line)
	segs := m.highlightedLine(line, raw)
	spans := make([]render.Span, len(segs))
	for i, seg := range segs {
		spans[i] = render.Span{Text: seg.Text, Style: seg.Style}
	}
	rendered := render.Build(raw, spans)

	lineStart := m.buf.LineStart(line)
	lineEnd := lineStart + len([]rune(raw))

	if m.hasSelection() {
		start, end := m.normalizedSelection()
		clipStart := max(start, lineStart)
		clipEnd := min(end, lineEnd)
		if clipStart < clipEnd {
			rendered.Restyle(clipStart-lineStart, clipEnd-lineStart, m.selectionStyle)
		}
	}

	if len(m.searchMatches) > 0 && m.searchQuery != "" {
		queryLen := len([]rune(m.searchQuery))
		for _, pos := range m.searchMatches {
			if pos >= lineEnd {
				break
			}
			if pos+queryLen <= lineStart {
				continue
			}
			start := max(pos, lineStart) - lineStart
			end := min(pos+queryLen, lineEnd) - lineStart
			rendered.Restyle(start, end, m.matchStyle)
		}
		if m.searchCurrent >= 0 && m.searchCurrent < len(m.searchMatches) {
			pos := m.searchMatches[m.searchCurrent]
			if pos >= lineStart && pos < lineEnd {
				start := pos - lineStart
				end := min(pos+queryLen, lineEnd) - lineStart
				rendered.Restyle(start, end, m.currentMatch)
			}
		}
	}

	rendered.Expand(tabDisplayWidth, true)
	return rendered
}

func (m *Model) highlightedLine(line int, raw string) []highlight.StyledSegment {
	theme := m.highlighter.Theme()
	if entry, ok := m.hlCache[line]; ok &&
		entry.text == raw && entry.lang == m.language && entry.theme == theme {
		return entry.segs
	}
	segs := m.highlighter.HighlightLine(raw, m.language)
	if m.hlCache == nil || len(m.hlCache) > 20000 {
		m.hlCache = make(map[int]hlCacheEntry)
	}
	m.hlCache[line] = hlCacheEntry{text: raw, lang: m.language, theme: theme, segs: segs}
	return segs
}

// layoutBands returns the visual bands of a line for word wrap.
func (m *Model) layoutBands(line, textWidth int) [][2]int {
	l := render.Build(m.buf.Line(line), nil)
	l.Expand(tabDisplayWidth, true)
	return render.Wrap(l.WrapText(), textWidth)
}

// ensureCursorVisible scrolls the viewport to keep the cursor visible, with a
// two-line scrolloff and sub-row awareness when word wrap is on.
func (m *Model) ensureCursorVisible() {
	width := m.textWidth()
	height := m.contentHeight()

	if !m.config.WordWrap {
		margin := 0
		if m.buf.LineCount() > height {
			margin = min(2, height/4)
		}
		m.viewport.EnsureVisibleWithMargin(m.cursor.Line, m.displayCursorCol(), margin)
		return
	}

	bands := m.layoutBands(m.cursor.Line, width)
	cell := m.displayCursorCol()
	cursorBand := len(bands) - 1
	for i, band := range bands {
		if cell < band[1] {
			cursorBand = i
			break
		}
	}

	scrollY := m.viewport.ScrollY()
	if scrollY >= m.buf.LineCount() {
		scrollY = m.buf.LineCount() - 1
	}
	sub := m.viewport.ScrollSubRow()
	if m.cursor.Line < scrollY {
		scrollY = m.cursor.Line
		sub = 0
	}

	startBands := m.layoutBands(scrollY, width)
	if sub >= len(startBands) {
		sub = len(startBands) - 1
	}
	if sub < 0 {
		sub = 0
	}

	rows := -sub
	for l := scrollY; l < m.cursor.Line; l++ {
		rows += len(m.layoutBands(l, width))
	}
	visual := rows + cursorBand

	margin := 0
	if m.buf.LineCount() > height {
		margin = min(2, height/4)
	}
	if visual < margin {
		scrollY, sub = m.scrollRowsUp(scrollY, sub, margin-visual, width)
	}
	if visual >= height-margin {
		scrollY, sub = m.scrollRowsDown(scrollY, sub, visual-(height-1-margin), width)
	}

	m.viewport.ScrollTo(scrollY, m.viewport.ScrollX())
	m.viewport.SetScrollSubRow(sub)
}

func (m *Model) scrollRowsDown(scrollY, sub, rows, width int) (int, int) {
	for rows > 0 {
		bands := m.layoutBands(scrollY, width)
		remaining := len(bands) - sub
		if rows < remaining {
			return scrollY, sub + rows
		}
		rows -= remaining
		scrollY++
		sub = 0
		if scrollY >= m.buf.LineCount() {
			last := m.buf.LineCount() - 1
			return last, max(0, len(m.layoutBands(last, width))-1)
		}
	}
	return scrollY, sub
}

func (m *Model) scrollRowsUp(scrollY, sub, rows, width int) (int, int) {
	for rows > 0 {
		if sub > 0 {
			dec := min(sub, rows)
			sub -= dec
			rows -= dec
			continue
		}
		if scrollY == 0 {
			return 0, 0
		}
		scrollY--
		bands := m.layoutBands(scrollY, width)
		sub = len(bands) - 1
		rows--
	}
	return scrollY, sub
}

// wrapText is kept for the legacy wrap tests.
func wrapText(text string, width int) []string {
	bands := render.Wrap(text, width)
	out := make([]string, 0, len(bands))
	for _, band := range bands {
		out = append(out, sliceCells(text, band[0], band[1]))
	}
	return out
}

func sliceCells(s string, start, end int) string {
	var sb strings.Builder
	col := 0
	for _, r := range s {
		w := ansi.StringWidth(string(r))
		if col >= start && col+w <= end {
			sb.WriteRune(r)
		}
		col += w
	}
	return sb.String()
}

// --- Go-to-Line ---

func (m *Model) renderGoToLine() string {
	lines := []string{
		fmt.Sprintf("Go to line: %s", m.goToLineInput),
		"",
		"Enter to confirm, Esc to cancel",
	}
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center,
		m.paletteStyle.Render(strings.Join(lines, "\n")))
}

// --- Search bar rendering ---

func (m *Model) renderSearchBar() string {
	width := m.viewport.Width()
	innerWidth := max(0, width-2)

	findFocused := m.mode == ModeSearch || m.searchFocus == SearchFocusFind
	find := "Find: " + m.searchQuery
	if findFocused {
		find = "[" + find + "]"
	}

	text := find
	if m.mode == ModeReplace {
		replace := "Replace: " + m.replaceQuery
		if m.searchFocus == SearchFocusReplace {
			replace = "[" + replace + "]"
		}
		text = find + "  " + replace
	}

	if len(m.searchMatches) > 0 {
		text += fmt.Sprintf("  [%d/%d]", m.searchCurrent+1, len(m.searchMatches))
	} else if m.searchQuery != "" && !m.searchLiveAvailable() {
		text += "  Enter to search"
	}

	return m.searchStyle.Render(render.Fit(text, innerWidth))
}

// --- Status bar ---

type statusField struct {
	text     string
	priority int
}

func (m *Model) renderStatus() string {
	width := m.viewport.Width()
	if width < 1 {
		width = 1
	}

	fname := m.filename
	if fname == "" {
		fname = "[new]"
	}
	if m.modified {
		fname += " ●"
	}
	lang := m.language
	if lang == "" {
		lang = "text"
	}

	fields := []statusField{
		{text: fname, priority: 100},
		{text: fmt.Sprintf("L:%d C:%d", m.cursor.Line+1, m.cursor.Col+1), priority: 90},
		{text: lang, priority: 70},
	}
	if len(m.extraCursors) > 0 {
		fields = append(fields, statusField{text: fmt.Sprintf("%d cursors", len(m.extraCursors)+1), priority: 60})
	}
	if alive, errs, warns := m.lspStatus(); alive && (errs > 0 || warns > 0) {
		diag := ""
		if errs > 0 {
			diag += fmt.Sprintf("E:%d", errs)
		}
		if warns > 0 {
			if diag != "" {
				diag += " "
			}
			diag += fmt.Sprintf("W:%d", warns)
		}
		fields = append(fields, statusField{text: diag, priority: 80})
	}
	flags := ""
	if m.config.AutoSaveEnabled {
		flags += " [AutoSave]"
	}
	if m.config.VimMode {
		flags += " [VIM]"
	}
	flags += " [Theme:" + m.config.Theme + "]"
	fields = append(fields, statusField{text: flags, priority: 50})

	if m.errorMessage != "" {
		fields = append(fields, statusField{text: "ERROR: " + oneLine(m.errorMessage), priority: 85})
	} else {
		fields = append(fields, statusField{text: "Ctrl+S Save  Ctrl+Q Quit", priority: 40})
	}

	joined := joinStatus(fields)
	for ansi.StringWidth(joined) > width && len(fields) > 1 {
		lowest := 0
		for i := 1; i < len(fields); i++ {
			if fields[i].priority < fields[lowest].priority {
				lowest = i
			}
		}
		fields = append(fields[:lowest], fields[lowest+1:]...)
		joined = joinStatus(fields)
	}

	barStyle := lipgloss.NewStyle().
		Background(lipgloss.Color("236")).
		Foreground(lipgloss.Color("252"))
	return barStyle.Render(render.Fit(joined, width))
}

func joinStatus(fields []statusField) string {
	parts := make([]string, 0, len(fields))
	for _, f := range fields {
		if f.text != "" {
			parts = append(parts, f.text)
		}
	}
	return strings.Join(parts, "  ")
}

func oneLine(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\n", " "), "\r", " ")
}

// --- Confirm dialog ---

func (m *Model) renderConfirm() string {
	var msg, buttons string
	switch m.confirmAction {
	case ConfirmOverwrite:
		msg = "File changed on disk. Overwrite?"
		buttons = "\n\n" + m.confirmBtnStyle.Render("[Y] Overwrite") + "  [N] Cancel"
	case ConfirmQuit:
		msg = "File modified! Save before quitting?"
		buttons = "\n\n" + m.confirmBtnStyle.Render("[S] Save") + "  [D] Discard  [C] Cancel"
	default:
		msg = "File modified! Save before closing?"
		buttons = "\n\n" + m.confirmBtnStyle.Render("[S] Save") + "  [D] Discard  [C] Cancel"
	}
	dialog := m.confirmStyle.Render(msg + buttons)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, dialog)
}

// --- Palette ---

func (m *Model) renderPalette() string {
	maxItems := 10
	start := m.paletteSel - 5
	if start < 0 {
		start = 0
	}
	end := start + maxItems
	if end > len(m.paletteResults) {
		end = len(m.paletteResults)
	}

	items := []string{m.paletteInput.Render("> " + m.paletteQuery)}
	if len(m.paletteQuery) == 0 {
		items = append(items, m.paletteShortcut.Render("  Type to search commands..."))
	}
	if len(m.paletteResults) == 0 && len(m.paletteQuery) > 0 {
		items = append(items, m.paletteShortcut.Render("  No commands found"))
	}

	for i := start; i < end; i++ {
		a := m.paletteResults[i]
		line := fmt.Sprintf("  %-30s", a.Label)
		if a.Shortcut != "" {
			line += " " + m.paletteShortcut.Render(a.Shortcut)
		}
		if i == m.paletteSel {
			items = append(items, m.paletteActive.Render(strings.TrimRight(line, " ")))
		} else {
			items = append(items, line)
		}
	}

	content := strings.Join(items, "\n")
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center,
		m.paletteStyle.Render(content))
}

// --- Welcome Screen ---

func (m *Model) renderWelcome() string {
	logo := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("214")).Render("  cmdit " + buildVersion)
	lines := []string{
		logo,
		"",
		"Text editor for humans",
		"",
	}

	if len(m.recentFiles) > 0 {
		lines = append(lines, lipgloss.NewStyle().Bold(true).Render("Recent files:"))
		for i, f := range m.recentFiles {
			if i >= 5 {
				break
			}
			lines = append(lines, fmt.Sprintf("  %d. %s", i+1, f.Path))
		}
		lines = append(lines, "")
	}

	lines = append(lines,
		"Enter   New file",
		"Ctrl+O  Open file",
		"Ctrl+P  Command palette",
		"Ctrl+Q  Quit",
		"",
		"Start typing to create a new file...",
	)
	if m.errorMessage != "" {
		lines = append(lines, "", "ERROR: "+oneLine(m.errorMessage))
	}
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, strings.Join(lines, "\n"))
}

// --- File Picker ---

func (m *Model) renderFilePicker() string {
	lines := []string{
		fmt.Sprintf("Open: %s > %s", m.filePickerDir, m.filePickerQuery),
		"",
	}

	start := m.filePickerSel - 10
	if start < 0 {
		start = 0
	}
	end := start + 20
	if end > len(m.filePickerFiles) {
		end = len(m.filePickerFiles)
	}

	for i := start; i < end; i++ {
		line := "  " + m.filePickerFiles[i]
		if i == m.filePickerSel {
			line = m.paletteActive.Render(line)
		}
		lines = append(lines, line)
	}
	if len(m.filePickerFiles) == 0 {
		lines = append(lines, "  (empty directory)")
	}
	if m.errorMessage != "" {
		lines = append(lines, "", "ERROR: "+oneLine(m.errorMessage))
	}

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center,
		m.paletteStyle.Render(strings.Join(lines, "\n")))
}

// --- Save As ---

func (m *Model) renderSaveAs() string {
	lines := []string{
		"Save as:",
		"",
		"> " + m.saveAsQuery,
		"",
		"Enter to confirm, Esc to cancel",
	}
	if m.errorMessage != "" {
		lines = append(lines, "", "ERROR: "+oneLine(m.errorMessage))
	}
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center,
		m.paletteStyle.Render(strings.Join(lines, "\n")))
}

// --- Rename bar ---

func (m *Model) renderRenameBar() string {
	width := m.viewport.Width()
	innerWidth := max(0, width-2)

	oldName := m.filename
	if oldName == "" {
		oldName = "(new)"
	}
	text := fmt.Sprintf("Rename: %s → %s", oldName, m.renameInput)
	if m.renameError != "" {
		text += "  (" + m.renameError + ")"
	}
	return m.searchStyle.Render(render.Fit(text, innerWidth))
}
