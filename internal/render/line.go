// Package render builds styled lines from plain buffer text and renders them
// in terminal cells without ever slicing ANSI sequences.
package render

import (
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// Span is a plain-text segment with a style. Spans cover the raw buffer text
// exactly and contain no ANSI sequences.
type Span struct {
	Text  string
	Style lipgloss.Style
}

type lineSpan struct {
	text  []rune
	style lipgloss.Style
}

// Line is a styled line. Restyle operates on rune indices of the raw buffer
// text; Expand converts tabs and control characters into display cells.
type Line struct {
	spans    []lineSpan
	expanded bool
	width    int
	plain    string
	wrapText string
}

// Build composes a line from raw buffer text and syntax segments. If the
// segments do not cover raw exactly, Build falls back to one unstyled span.
func Build(raw string, segs []Span) Line {
	var sb strings.Builder
	for _, seg := range segs {
		sb.WriteString(seg.Text)
	}
	if sb.String() != raw {
		if raw == "" {
			return Line{expanded: false}
		}
		return Line{spans: []lineSpan{{text: []rune(raw)}}}
	}

	spans := make([]lineSpan, 0, len(segs))
	for _, seg := range segs {
		if seg.Text == "" {
			continue
		}
		spans = append(spans, lineSpan{text: []rune(seg.Text), style: seg.Style})
	}
	return Line{spans: spans}
}

// Restyle applies st to the raw rune range [start,end). It must run before
// Expand; calls after Expand are ignored.
func (l *Line) Restyle(start, end int, st lipgloss.Style) {
	if l.expanded {
		return
	}
	total := l.RuneLen()
	if start < 0 {
		start = 0
	}
	if end > total {
		end = total
	}
	if start >= end {
		return
	}

	out := make([]lineSpan, 0, len(l.spans)+2)
	offset := 0
	for _, sp := range l.spans {
		s := offset
		e := offset + len(sp.text)
		offset = e

		if e <= start || s >= end {
			out = append(out, sp)
			continue
		}
		if s < start {
			out = append(out, lineSpan{text: sp.text[:start-s], style: sp.style})
		}
		midStart := max(s, start)
		midEnd := min(e, end)
		if midStart < midEnd {
			out = append(out, lineSpan{
				text:  sp.text[midStart-s : midEnd-s],
				style: st,
			})
		}
		if e > end {
			out = append(out, lineSpan{text: sp.text[end-s:], style: sp.style})
		}
	}
	l.spans = out
	l.width = 0
	l.plain = ""
	l.wrapText = ""
}

// Expand converts tabs to the next tab stop and, when guides is true,
// replaces the space at indent boundaries with '│'. Display width is preserved.
func (l *Line) Expand(tabWidth int, guides bool) {
	if l.expanded {
		return
	}
	if tabWidth <= 0 {
		tabWidth = 4
	}

	indent := 0
	inIndent := true
	for _, sp := range l.spans {
		for _, r := range sp.text {
			if !inIndent {
				break
			}
			switch r {
			case ' ':
				indent++
			case '\t':
				indent += tabWidth - indent%tabWidth
			default:
				inIndent = false
			}
		}
		if !inIndent {
			break
		}
	}

	col := 0
	inIndent = true
	out := make([]lineSpan, 0, len(l.spans))
	var plain strings.Builder
	var wrap strings.Builder

	for _, sp := range l.spans {
		buf := make([]rune, 0, len(sp.text))
		for _, r := range sp.text {
			switch {
			case r == '\t':
				n := tabWidth - col%tabWidth
				for k := 0; k < n; k++ {
					if guides && inIndent && col%tabWidth == tabWidth-1 {
						buf = append(buf, '│')
						wrap.WriteRune(' ')
					} else {
						buf = append(buf, ' ')
						wrap.WriteRune(' ')
					}
					col++
				}
			case r < 0x20 || r == 0x7F:
				ch := byte('?')
				if r < 0x20 {
					ch = byte(r) + 0x40
				}
				buf = append(buf, '^', rune(ch))
				wrap.WriteRune('^')
				wrap.WriteRune(rune(ch))
				col += 2
				inIndent = false
			case r == ' ':
				if guides && inIndent && col%tabWidth == tabWidth-1 {
					buf = append(buf, '│')
				} else {
					buf = append(buf, ' ')
				}
				wrap.WriteRune(' ')
				col++
			default:
				buf = append(buf, r)
				wrap.WriteRune(r)
				col += ansi.StringWidth(string(r))
				inIndent = false
			}
		}
		if len(buf) > 0 {
			out = append(out, lineSpan{text: buf, style: sp.style})
			plain.WriteString(string(buf))
		}
	}

	l.spans = out
	l.expanded = true
	l.plain = plain.String()
	l.wrapText = wrap.String()
	l.width = col
}

// Width returns the display width in cells.
func (l Line) Width() int {
	if l.expanded {
		return l.width
	}
	if l.plain == "" && len(l.spans) == 0 {
		return 0
	}
	return ansi.StringWidth(l.rawString())
}

// Plain returns the expanded text without ANSI sequences.
func (l Line) Plain() string {
	if l.expanded {
		return l.plain
	}
	return l.rawString()
}

// WrapText returns the expanded text with indent guides rendered as spaces,
// so word wrap breaks on the real indentation.
func (l Line) WrapText() string {
	if l.expanded {
		return l.wrapText
	}
	return l.rawString()
}

// RuneLen returns the number of runes in the raw text.
func (l Line) RuneLen() int {
	n := 0
	for _, sp := range l.spans {
		n += len(sp.text)
	}
	return n
}

// RenderWindow returns a styled string covering exactly right-left cells:
// it skips [0,left), renders [left,right), and pads the remainder with spaces.
func (l Line) RenderWindow(left, right int) string {
	if right <= left {
		return ""
	}
	if left < 0 {
		left = 0
	}

	var sb strings.Builder
	for _, sp := range l.spans {
		sb.WriteString(sp.style.Render(string(sp.text)))
	}
	full := sb.String()

	visible := ansi.TruncateLeft(full, left, "")
	visible = ansi.Truncate(visible, right-left, "")
	missing := (right - left) - ansi.StringWidth(visible)
	if missing > 0 {
		visible += strings.Repeat(" ", missing)
	}
	return visible
}

// DisplayCell converts a raw rune index into a display cell column.
func DisplayCell(raw string, runeIndex, tabWidth int) int {
	if tabWidth <= 0 {
		tabWidth = 4
	}
	if runeIndex <= 0 {
		return 0
	}
	col := 0
	idx := 0
	for _, r := range raw {
		if idx >= runeIndex {
			break
		}
		col += cellWidth(r, col, tabWidth)
		idx++
	}
	return col
}

// RuneIndexAt returns the raw rune index whose display column contains cell.
func RuneIndexAt(raw string, cell, tabWidth int) int {
	if tabWidth <= 0 {
		tabWidth = 4
	}
	if cell <= 0 {
		return 0
	}
	col := 0
	idx := 0
	for _, r := range raw {
		w := cellWidth(r, col, tabWidth)
		if cell < col+w {
			return idx
		}
		col += w
		idx++
	}
	return idx
}

// CellWidth returns the display width of one rune at a given column.
func CellWidth(r rune, col, tabWidth int) int {
	return cellWidth(r, col, tabWidth)
}

func cellWidth(r rune, col, tabWidth int) int {
	switch {
	case r == '\t':
		return tabWidth - col%tabWidth
	case r < 0x20 || r == 0x7F:
		return 2
	default:
		return ansi.StringWidth(string(r))
	}
}

func (l Line) rawString() string {
	var sb strings.Builder
	for _, sp := range l.spans {
		sb.WriteString(string(sp.text))
	}
	return sb.String()
}

// RuneCount is a helper for callers that need the rune length of raw text.
func RuneCount(s string) int {
	return utf8.RuneCountInString(s)
}
