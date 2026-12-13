package buffer

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

func TestLineIndexInvariants(t *testing.T) {
	b := NewBufferFromString("abc\ndef\nghi")
	assertLineIndex(t, b)

	if got := b.Line(1); got != "def" {
		t.Fatalf("Line(1) = %q, want def", got)
	}
	if got := b.Index(1, 2); got != 6 {
		t.Fatalf("Index(1,2) = %d, want 6", got)
	}
	line, col := b.LineCol(6)
	if line != 1 || col != 2 {
		t.Fatalf("LineCol(6) = (%d,%d), want (1,2)", line, col)
	}
	if got := b.LineStart(3); got != b.Len() {
		t.Fatalf("LineStart(LineCount) = %d, want %d", got, b.Len())
	}
}

func TestLineIndexTrailingNewline(t *testing.T) {
	b := NewBufferFromString("a\n")
	assertLineIndex(t, b)
	if b.LineCount() != 2 {
		t.Fatalf("LineCount = %d, want 2", b.LineCount())
	}
	if got := b.Line(1); got != "" {
		t.Fatalf("Line(1) = %q, want empty", got)
	}
	if got := b.LineStart(1); got != 2 {
		t.Fatalf("LineStart(1) = %d, want 2", got)
	}
}

func TestLineIndexMultibyteInsert(t *testing.T) {
	b := NewBufferFromString("ab")
	b.MoveGapLeft()
	b.InsertString("é\nx")
	assertLineIndex(t, b)
	if got := b.Line(0); got != "aé" {
		t.Fatalf("Line(0) = %q, want aé", got)
	}
	if got := b.Line(1); got != "xb" {
		t.Fatalf("Line(1) = %q, want xb", got)
	}
}

func TestLineIndexDeletingNewline(t *testing.T) {
	b := NewBufferFromString("ab\ncd\nef")
	for i := 0; i < 5; i++ {
		b.MoveGapLeft()
	}
	b.Backspace()
	assertLineIndex(t, b)
	if b.String() != "abcd\nef" {
		t.Fatalf("String = %q", b.String())
	}
	if got := b.LineStart(1); got != 5 {
		t.Fatalf("LineStart(1) = %d, want 5", got)
	}
}

func TestLineIndexRandomMutations(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	for run := 0; run < 50; run++ {
		b := NewBufferFromString("start\nsecond line\nthird")
		for step := 0; step < 300; step++ {
			switch rng.Intn(5) {
			case 0:
				b.InsertString(randomText(rng))
			case 1:
				b.Insert('\n')
			case 2:
				b.Backspace()
			case 3:
				b.DeleteForward()
			case 4:
				if rng.Intn(2) == 0 {
					b.MoveGapLeft()
				} else {
					b.MoveGapRight()
				}
			}
			assertLineIndex(t, b)
		}
	}
}

func randomText(rng *rand.Rand) string {
	alphabet := []rune("abc \né漢")
	n := rng.Intn(6)
	var sb strings.Builder
	for i := 0; i < n; i++ {
		sb.WriteRune(alphabet[rng.Intn(len(alphabet))])
	}
	return sb.String()
}

func assertLineIndex(t *testing.T, b *Buffer) {
	t.Helper()
	if b.LineCount() <= 0 {
		t.Fatalf("LineCount = %d", b.LineCount())
	}
	if got := b.LineStart(0); got != 0 {
		t.Fatalf("LineStart(0) = %d, want 0", got)
	}
	if got := b.LineStart(b.LineCount()); got != b.Len() {
		t.Fatalf("LineStart(LineCount) = %d, want Len %d", got, b.Len())
	}
	lines := b.Lines()
	if len(lines) != b.LineCount() {
		t.Fatalf("len(Lines) = %d, LineCount = %d", len(lines), b.LineCount())
	}
	for i := 0; i < b.LineCount(); i++ {
		line := b.Line(i)
		if line != lines[i] {
			t.Fatalf("Line(%d) = %q, Lines = %q", i, line, lines[i])
		}
		if i+1 < b.LineCount() {
			want := b.LineStart(i) + len([]rune(line)) + 1
			if got := b.LineStart(i + 1); got != want {
				t.Fatalf("LineStart(%d) = %d, want %d (line %q)", i+1, got, want, line)
			}
		}
		if got := b.Index(i, 0); got != b.LineStart(i) {
			t.Fatalf("Index(%d,0) = %d, want %d", i, got, b.LineStart(i))
		}
		gotLine, gotCol := b.LineCol(b.LineStart(i))
		if gotLine != i || gotCol != 0 {
			t.Fatalf("LineCol(LineStart(%d)) = (%d,%d)", i, gotLine, gotCol)
		}
	}
	if got := b.String(); got != strings.Join(lines, "\n") {
		t.Fatalf("String() does not match Lines(): %q vs %q", got, strings.Join(lines, "\n"))
	}
}

func BenchmarkLineStart100k(b *testing.B) {
	buf := makeLargeBuffer(100000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = buf.LineStart(75000)
	}
}

func BenchmarkLineCount100k(b *testing.B) {
	buf := makeLargeBuffer(100000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = buf.LineCount()
	}
}

func makeLargeBuffer(lines int) *Buffer {
	var sb strings.Builder
	for i := 0; i < lines; i++ {
		fmt.Fprintf(&sb, "line %d\n", i)
	}
	return NewBufferFromString(sb.String())
}
