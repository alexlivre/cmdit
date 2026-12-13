package editor

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/alexlivre/cmdit/internal/buffer"
)

func BenchmarkBufferInsert(b *testing.B) {
	for n := 0; n < b.N; n++ {
		m := New()
		for i := 0; i < 1000; i++ {
			m.buf.Insert('x')
		}
	}
}

func BenchmarkBufferInsertWithCursor(b *testing.B) {
	for n := 0; n < b.N; n++ {
		m := New()
		m.mode = ModeNormal
		for i := 0; i < 1000; i++ {
			m.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
		}
	}
}

func benchLineIndex(b *testing.B, lines int, fn func(*buffer.Buffer) int) {
	var sb strings.Builder
	for i := 0; i < lines; i++ {
		sb.WriteString("line content\n")
	}
	buf := buffer.NewBufferFromString(sb.String())
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = fn(buf)
	}
}

func BenchmarkLineStart1k(b *testing.B) {
	benchLineIndex(b, 1000, func(buf *buffer.Buffer) int { return buf.LineStart(500) })
}

func BenchmarkLineStart100k(b *testing.B) {
	benchLineIndex(b, 100000, func(buf *buffer.Buffer) int { return buf.LineStart(50000) })
}

func BenchmarkLineCount1k(b *testing.B) {
	benchLineIndex(b, 1000, func(buf *buffer.Buffer) int { return buf.LineCount() })
}

func BenchmarkLineCount100k(b *testing.B) {
	benchLineIndex(b, 100000, func(buf *buffer.Buffer) int { return buf.LineCount() })
}

func BenchmarkRenderSmallFile(b *testing.B) {
	m := New()
	m.mode = ModeNormal
	m.viewport.Resize(80, 24)

	// 50 lines of text
	for l := 0; l < 50; l++ {
		line := fmt.Sprintf("Line %d: some text for rendering test", l)
		for _, r := range line {
			m.buf.Insert(r)
		}
		m.buf.Insert('\n')
	}

	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		_ = m.View()
	}
}

func BenchmarkRenderLargeFile(b *testing.B) {
	m := New()
	m.mode = ModeNormal
	m.viewport.Resize(80, 24)

	// 500 lines of text
	for l := 0; l < 500; l++ {
		line := fmt.Sprintf("Line %d: some text for rendering benchmark test", l)
		for _, r := range line {
			m.buf.Insert(r)
		}
		m.buf.Insert('\n')
	}

	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		_ = m.View()
	}
}

func BenchmarkTyping100kLines(b *testing.B) {
	m := New()
	m.mode = ModeNormal
	var sb strings.Builder
	for i := 0; i < 100000; i++ {
		sb.WriteString("func example() { return }\n")
	}
	m.buf = buffer.NewBufferFromString(sb.String())
	m.syncGapToCursor()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.handleRune([]rune{'x'})
	}
}

func BenchmarkRender100kLines(b *testing.B) {
	m := New()
	m.mode = ModeNormal
	m.viewport.Resize(120, 40)
	var sb strings.Builder
	for i := 0; i < 100000; i++ {
		sb.WriteString("func example() { return 0 } // some highlighted text\n")
	}
	m.buf = buffer.NewBufferFromString(sb.String())
	m.syncGapToCursor()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = m.View()
	}
}

func BenchmarkLiveSearch100kLines(b *testing.B) {
	m := New()
	m.mode = ModeSearch
	m.viewport.Resize(120, 40)
	var sb strings.Builder
	for i := 0; i < 100000; i++ {
		sb.WriteString("func example() { return 0 } // highlighted text\n")
	}
	m.buf = buffer.NewBufferFromString(sb.String())
	m.ensureSearchIndex()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.searchQuery = ""
		for _, r := range "func" {
			m.handleSearchKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		}
	}
}

func BenchmarkSearchInLargeFile(b *testing.B) {
	m := New()
	m.mode = ModeSearch

	// 200 lines with searchable content
	for l := 0; l < 200; l++ {
		line := fmt.Sprintf("Line %d: target search word", l)
		for _, r := range line {
			m.buf.Insert(r)
		}
		m.buf.Insert('\n')
	}

	m.searchQuery = "target"

	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		m.performSearch()
	}
}
