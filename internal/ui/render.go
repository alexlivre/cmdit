package ui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/alexb/cmdit/internal/editor"
	"github.com/alexb/cmdit/internal/highlight"
	"github.com/alexb/cmdit/internal/opentui"
)

// buildEditorLineChunks renders a single visible editor line into truecolor
// OpenTUI StyledChunks with zero ANSI escape sequences!
// Handles: line numbers (absolute/relative), LSP diagnostic dots, current line
// highlight, indent guides, Chroma syntax highlighting, selection highlight,
// search match highlight, current match highlight, bracket match, and multi-cursor.
func buildEditorLineChunks(
	m *editor.Model,
	pal highlight.ThemePalette,
	lineIdx int,
	rawLine string,
	lineNumWidth int,
	showLineNums bool,
	relativeNums bool,
	showIndentGuides bool,
	highlightCurLine bool,
	scrollX int,
	textWidth int,
) []opentui.StyledChunk {
	var chunks []opentui.StyledChunk
	curLine, curCol := m.CursorPos()
	isCurLine := lineIdx == curLine

	lineBG := opentui.RGB3(pal.BG)
	if highlightCurLine && isCurLine {
		lineBG = opentui.RGB3(pal.CurrentLineBG)
	}

	// 1. Gutter (line number + diagnostic marker)
	if showLineNums {
		sev, _ := m.DiagnosticOnLine(lineIdx)
		marker := " "
		markerFG := opentui.RGB3(pal.GutterFG)
		if sev == 1 {
			marker = "●"
			markerFG = opentui.RGB3(pal.Error)
		} else if sev == 2 {
			marker = "●"
			markerFG = opentui.RGB3(pal.Warning)
		}
		chunks = append(chunks, opentui.StyledChunk{
			Text:  marker,
			FG:    markerFG,
			HasFG: true,
			BG:    lineBG,
			HasBG: true,
		})

		displayNum := lineIdx + 1
		if relativeNums && !isCurLine {
			d := lineIdx - curLine
			if d < 0 {
				d = -d
			}
			displayNum = d
		}
		numFG := opentui.RGB3(pal.GutterFG)
		var numAttr uint32
		if isCurLine {
			numFG = opentui.RGB3(pal.GutterActiveFG)
			numAttr = opentui.AttrBold
		}
		chunks = append(chunks, opentui.StyledChunk{
			Text:       fmt.Sprintf("%*d ", lineNumWidth, displayNum),
			FG:         numFG,
			HasFG:      true,
			BG:         lineBG,
			HasBG:      true,
			Attributes: numAttr,
		})
	}

	// 2. Build per-rune style array from Chroma truecolor spans (pure rune space, zero ANSI corruption!)
	runes := []rune(rawLine)
	if len(runes) == 0 {
		// Pad empty line so current line tint fills cleanly.
		if textWidth > 0 {
			chunks = append(chunks, opentui.StyledChunk{
				Text:  strings.Repeat(" ", min(textWidth, 120)),
				FG:    opentui.RGB3(pal.FG),
				HasFG: true,
				BG:    lineBG,
				HasBG: true,
			})
		}
		return chunks
	}

	type cellStyle struct {
		ch   rune
		fg   opentui.Color
		bg   opentui.Color
		attr uint32
	}
	cells := make([]cellStyle, len(runes))
	defaultFG := opentui.RGB3(pal.FG)
	for i, r := range runes {
		cells[i] = cellStyle{ch: r, fg: defaultFG, bg: lineBG}
	}

	// Syntax highlighting spans
	spans := m.Highlighter().HighlightLineSpans(rawLine, m.Language())
	pos := 0
	for _, sp := range spans {
		fg := defaultFG
		if sp.HasFG {
			fg = opentui.RGB3(sp.FG)
		}
		bg := lineBG
		if sp.HasBG {
			bg = opentui.RGB3(sp.BG)
		}
		var attr uint32
		if sp.Bold {
			attr |= opentui.AttrBold
		}
		if sp.Italic {
			attr |= opentui.AttrItalic
		}
		if sp.Underline {
			attr |= opentui.AttrUnderline
		}
		for _, r := range sp.Text {
			if pos >= len(cells) {
				break
			}
			_ = r
			cells[pos].fg = fg
			cells[pos].bg = bg
			cells[pos].attr = attr
			pos++
		}
	}

	// Indent guides (drawn cleanly on leading whitespace cells only!)
	if showIndentGuides && strings.TrimSpace(rawLine) != "" {
		tabW := m.Config().TabWidth
		if tabW <= 0 {
			tabW = 4
		}
		indent := 0
		for _, r := range runes {
			if r == ' ' {
				indent++
			} else if r == '\t' {
				indent += tabW
			} else {
				break
			}
		}
		guideFG := opentui.RGB3(pal.IndentGuide)
		for i := tabW; i < indent && i < len(cells); i += tabW {
			if cells[i].ch == ' ' {
				cells[i].ch = '│'
				cells[i].fg = guideFG
			}
		}
	}

	// Bracket matching highlight
	if ol, oc, cl, cc, ok := m.FindMatchingBracket(); ok {
		bBG := opentui.RGB3(pal.BracketMatchBG)
		bFG := opentui.RGB3(pal.BracketMatchFG)
		if ol == lineIdx && oc >= 0 && oc < len(cells) {
			cells[oc].bg = bBG
			cells[oc].fg = bFG
			cells[oc].attr |= opentui.AttrBold | opentui.AttrUnderline
		}
		if cl == lineIdx && cc >= 0 && cc < len(cells) {
			cells[cc].bg = bBG
			cells[cc].fg = bFG
			cells[cc].attr |= opentui.AttrBold | opentui.AttrUnderline
		}
	}

	lineStart := m.Buffer().LineStart(lineIdx)

	// Search match highlighting (rune-space accurate!)
	query, _, matches, current := m.SearchStateSnapshot()
	if query != "" && len(matches) > 0 {
		qLen := utf8.RuneCountInString(query)
		mBG := opentui.RGB3(pal.SearchBG)
		mFG := opentui.RGB3(pal.SearchFG)
		cBG := opentui.RGB3(pal.SearchCurrentBG)
		cFG := opentui.RGB3(pal.SearchCurrentFG)
		for idx, matchPos := range matches {
			relStart := matchPos - lineStart
			relEnd := relStart + qLen
			if relEnd <= 0 || relStart >= len(cells) {
				continue
			}
			if relStart < 0 {
				relStart = 0
			}
			if relEnd > len(cells) {
				relEnd = len(cells)
			}
			bg, fg := mBG, mFG
			if idx == current {
				bg, fg = cBG, cFG
			}
			for j := relStart; j < relEnd; j++ {
				cells[j].bg = bg
				cells[j].fg = fg
			}
		}
	}

	// Selection highlight
	if selStart, selEnd, active := m.Selection(); active {
		relStart := selStart - lineStart
		relEnd := selEnd - lineStart
		if relEnd > 0 && relStart < len(cells) {
			if relStart < 0 {
				relStart = 0
			}
			if relEnd > len(cells) {
				relEnd = len(cells)
			}
			sBG := opentui.RGB3(pal.SelectionBG)
			for j := relStart; j < relEnd; j++ {
				cells[j].bg = sBG
			}
		}
	}

	// Extra cursors visual badge
	for _, ec := range m.ExtraCursors() {
		if ec.Line == lineIdx && ec.Col >= 0 && ec.Col < len(cells) {
			cells[ec.Col].bg = opentui.RGB3(pal.Accent)
			cells[ec.Col].fg = opentui.RGB3(pal.AccentFG)
		}
	}

	// Primary cursor soft echo when cursor is inside the line
	_ = curCol

	// 3. Apply horizontal scroll + width cap safely in rune-space (tabs expanded to spaces)
	start := scrollX
	if start < 0 {
		start = 0
	}
	if start >= len(cells) {
		return chunks
	}
	end := start + textWidth
	if end > len(cells) {
		end = len(cells)
	}
	visible := cells[start:end]

	// 4. Run-length merge adjacent cells with identical (fg, bg, attr) into minimal StyledChunks!
	var buf strings.Builder
	cur := visible[0]
	flush := func() {
		if buf.Len() == 0 {
			return
		}
		chunks = append(chunks, opentui.StyledChunk{
			Text:       buf.String(),
			FG:         cur.fg,
			HasFG:      true,
			BG:         cur.bg,
			HasBG:      true,
			Attributes: cur.attr,
		})
		buf.Reset()
	}

	tabW := m.Config().TabWidth
	if tabW <= 0 {
		tabW = 4
	}
	for _, c := range visible {
		if c.fg != cur.fg || c.bg != cur.bg || c.attr != cur.attr {
			flush()
			cur = c
		}
		if c.ch == '\t' {
			buf.WriteString(strings.Repeat(" ", tabW))
		} else {
			buf.WriteRune(c.ch)
		}
	}
	flush()

	return chunks
}
