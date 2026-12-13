// Package buffer implements a gap buffer for efficient text editing.
// A gap buffer maintains a "gap" (empty space) at the cursor position,
// so insertions and deletions at the cursor are O(1) without shifting data.
package buffer

import (
	"sort"
	"strings"
	"unicode/utf8"
)

const initialGapSize = 256

// Buffer stores text using a gap buffer data structure and keeps an index of
// line starts so that LineStart and LineCount are O(1).
type Buffer struct {
	data       []rune
	length     int
	gapStart   int
	gapEnd     int
	lineStarts []int
}

// NewBuffer creates an empty gap buffer.
func NewBuffer() *Buffer {
	return &Buffer{
		data:       make([]rune, initialGapSize),
		length:     0,
		gapStart:   0,
		gapEnd:     initialGapSize,
		lineStarts: []int{0},
	}
}

// NewBufferFromString creates a buffer initialized with the given text.
func NewBufferFromString(text string) *Buffer {
	b := NewBuffer()
	b.InsertString(text)
	return b
}

// Insert inserts a rune at the current gap position.
func (b *Buffer) Insert(r rune) {
	if b.gapStart == b.gapEnd {
		b.growGap()
	}
	b.data[b.gapStart] = r
	b.insertLineIndex(b.gapStart, string(r))
	b.gapStart++
	b.length++
}

// InsertString inserts a string at the current gap position.
func (b *Buffer) InsertString(s string) {
	if s == "" {
		return
	}
	runes := []rune(s)
	if b.gapStart+len(runes) > b.gapEnd {
		b.growGapTo(len(runes))
	}
	pos := b.gapStart
	copy(b.data[b.gapStart:], runes)
	b.insertLineIndex(pos, s)
	b.gapStart += len(runes)
	b.length += len(runes)
}

// Backspace removes the rune immediately left of the cursor (gap start).
// Returns true if a character was deleted.
func (b *Buffer) Backspace() bool {
	if b.gapStart == 0 {
		return false
	}
	pos := b.gapStart - 1
	r := b.data[pos]
	b.removeLineIndex(pos, r)
	b.gapStart--
	b.data[b.gapStart] = 0
	b.length--
	return true
}

// Delete removes the rune to the left of the gap (backspace).
// Deprecated: use Backspace instead.
func (b *Buffer) Delete() bool {
	return b.Backspace()
}

// DeleteForward removes the rune to the right of the gap (delete key).
// Returns true if a character was deleted.
func (b *Buffer) DeleteForward() bool {
	if b.gapEnd >= len(b.data) {
		return false
	}
	r := b.data[b.gapEnd]
	b.removeLineIndex(b.gapStart, r)
	b.gapEnd++
	b.length--
	return true
}

// MoveGapLeft moves the gap one position to the left.
// This has the effect of moving the cursor left.
// Returns the rune that was moved past (for display purposes), or 0.
func (b *Buffer) MoveGapLeft() rune {
	if b.gapStart == 0 {
		return 0
	}
	b.gapStart--
	b.gapEnd--
	ch := b.data[b.gapStart]
	b.data[b.gapEnd] = ch
	return ch
}

// MoveGapRight moves the gap one position to the right.
// This has the effect of moving the cursor right.
func (b *Buffer) MoveGapRight() {
	if b.gapEnd >= len(b.data) {
		return
	}
	b.data[b.gapStart] = b.data[b.gapEnd]
	b.gapStart++
	b.gapEnd++
}

// GapPosition returns the current cursor position (gap start index).
func (b *Buffer) GapPosition() int {
	return b.gapStart
}

// Len returns the logical length of the text (excluding the gap).
func (b *Buffer) Len() int {
	return b.length
}

// RuneAt returns the rune at the given logical index (0-based).
// Returns 0 if index is out of bounds.
func (b *Buffer) RuneAt(index int) rune {
	if index < 0 || index >= b.length {
		return 0
	}
	if index < b.gapStart {
		return b.data[index]
	}
	return b.data[index+(b.gapEnd-b.gapStart)]
}

// String returns the full text content as a string.
func (b *Buffer) String() string {
	var sb strings.Builder
	sb.Grow(b.length)
	for i := 0; i < b.gapStart; i++ {
		sb.WriteRune(b.data[i])
	}
	for i := b.gapEnd; i < len(b.data); i++ {
		sb.WriteRune(b.data[i])
	}
	return sb.String()
}

// Lines returns the text split into lines.
// It walks the whole buffer and must not be used on the render path; use Line.
func (b *Buffer) Lines() []string {
	return strings.Split(b.String(), "\n")
}

// LineCount returns the number of lines in the buffer.
func (b *Buffer) LineCount() int {
	return len(b.lineStarts)
}

// LineStart returns the logical index of the start of the given line (0-based).
func (b *Buffer) LineStart(line int) int {
	if line <= 0 {
		return 0
	}
	if line >= len(b.lineStarts) {
		return b.length
	}
	return b.lineStarts[line]
}

// Line returns the text of the given line without its trailing newline.
func (b *Buffer) Line(line int) string {
	if line < 0 || line >= len(b.lineStarts) {
		return ""
	}
	start := b.lineStarts[line]
	end := b.length
	if line+1 < len(b.lineStarts) {
		end = b.lineStarts[line+1] - 1
	}
	if end < start {
		end = start
	}
	return b.runesString(start, end)
}

// Index converts a (line, col) position to a logical index, clamping both.
func (b *Buffer) Index(line, col int) int {
	if line < 0 {
		return 0
	}
	if line >= len(b.lineStarts) {
		return b.length
	}
	start := b.lineStarts[line]
	length := b.lineLength(line)
	if col < 0 {
		col = 0
	}
	if col > length {
		col = length
	}
	return start + col
}

// LineCol converts a logical index to (line, col).
func (b *Buffer) LineCol(index int) (int, int) {
	if index <= 0 {
		return 0, 0
	}
	if index > b.length {
		index = b.length
	}
	line := sort.Search(len(b.lineStarts), func(i int) bool {
		return b.lineStarts[i] > index
	}) - 1
	if line < 0 {
		line = 0
	}
	return line, index - b.lineStarts[line]
}

// ByteOffset returns the byte offset corresponding to the given logical rune index.
func (b *Buffer) ByteOffset(logicalIndex int) int {
	offset := 0
	for i := 0; i < logicalIndex && i < b.length; i++ {
		r := b.RuneAt(i)
		offset += utf8.RuneLen(r)
	}
	return offset
}

func (b *Buffer) runesString(start, end int) string {
	if start < 0 {
		start = 0
	}
	if end > b.length {
		end = b.length
	}
	if end <= start {
		return ""
	}
	runes := make([]rune, 0, end-start)
	for i := start; i < end; i++ {
		runes = append(runes, b.RuneAt(i))
	}
	return string(runes)
}

// lineLength returns the rune count of line i, excluding the newline.
func (b *Buffer) lineLength(line int) int {
	start := b.lineStarts[line]
	if line+1 < len(b.lineStarts) {
		return b.lineStarts[line+1] - 1 - start
	}
	return b.length - start
}

// insertLineIndex updates the line index after inserting text at pos.
func (b *Buffer) insertLineIndex(pos int, text string) {
	var newStarts []int
	runeOffset := 0
	for _, r := range text {
		if r == '\n' {
			newStarts = append(newStarts, pos+runeOffset+1)
		}
		runeOffset++
	}
	inserted := runeOffset

	shifted := make([]int, 0, len(b.lineStarts)+len(newStarts))
	for _, start := range b.lineStarts {
		if start > pos {
			shifted = append(shifted, start+inserted)
		} else {
			shifted = append(shifted, start)
		}
	}
	if len(newStarts) == 0 {
		b.lineStarts = shifted
		return
	}

	// Existing starts greater than pos were shifted; inserted starts are already
	// in final coordinates. Merge both sorted lists.
	merged := make([]int, 0, len(shifted)+len(newStarts))
	i, j := 0, 0
	for i < len(shifted) && j < len(newStarts) {
		if shifted[i] <= newStarts[j] {
			merged = append(merged, shifted[i])
			i++
		} else {
			merged = append(merged, newStarts[j])
			j++
		}
	}
	merged = append(merged, shifted[i:]...)
	merged = append(merged, newStarts[j:]...)
	b.lineStarts = merged
}

// removeLineIndex updates the line index after removing r at pos.
func (b *Buffer) removeLineIndex(pos int, r rune) {
	if r == '\n' {
		// Remove the start of the line that followed the newline.
		target := pos + 1
		kept := b.lineStarts[:0]
		removed := false
		for _, start := range b.lineStarts {
			switch {
			case !removed && start == target:
				removed = true
			case start > target:
				kept = append(kept, start-1)
			default:
				kept = append(kept, start)
			}
		}
		b.lineStarts = kept
		return
	}

	kept := b.lineStarts[:0]
	for _, start := range b.lineStarts {
		if start > pos {
			kept = append(kept, start-1)
		} else {
			kept = append(kept, start)
		}
	}
	b.lineStarts = kept
}

func (b *Buffer) growGapTo(n int) {
	for b.gapEnd-b.gapStart < n {
		b.growGap()
	}
}

// growGap doubles the buffer size by reallocating.
func (b *Buffer) growGap() {
	newSize := len(b.data) * 2
	newData := make([]rune, newSize)

	// Copy text before gap
	copy(newData, b.data[:b.gapStart])

	// Copy text after gap (placed at the end with new gap in between)
	newGapStart := b.gapStart
	newGapEnd := newSize - (len(b.data) - b.gapEnd)
	copy(newData[newGapEnd:], b.data[b.gapEnd:])

	b.data = newData
	b.gapStart = newGapStart
	b.gapEnd = newGapEnd
}
