package render

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func TestBuildAndRestyle(t *testing.T) {
	raw := "abcdef"
	line := Build(raw, []Span{
		{Text: "abc", Style: lipgloss.NewStyle().Foreground(lipgloss.Color("1"))},
		{Text: "def", Style: lipgloss.NewStyle().Foreground(lipgloss.Color("2"))},
	})
	if line.RuneLen() != 6 {
		t.Fatalf("RuneLen = %d", line.RuneLen())
	}
	style := lipgloss.NewStyle().Background(lipgloss.Color("3"))
	line.Restyle(1, 4, style)
	if got := line.Plain(); got != raw {
		t.Fatalf("Plain = %q", got)
	}
	line.Expand(4, false)
	rendered := line.RenderWindow(0, 6)
	if got := ansi.Strip(rendered); got != raw {
		t.Fatalf("rendered = %q, want %q", got, raw)
	}
	if !strings.Contains(rendered, style.Render("bcd")) {
		t.Fatalf("restyled range missing style: %q", rendered)
	}
	if ansi.StringWidth(rendered) != 6 {
		t.Fatalf("width = %d, want 6", ansi.StringWidth(rendered))
	}
}

func TestBuildFallsBackWhenSegmentsDoNotCover(t *testing.T) {
	line := Build("hello", []Span{{Text: "hel"}})
	if got := line.Plain(); got != "hello" {
		t.Fatalf("Plain = %q, want hello", got)
	}
}

func TestExpandTabs(t *testing.T) {
	line := Build("a\tb", nil)
	line.Expand(4, false)
	if got := line.Plain(); got != "a   b" {
		t.Fatalf("Plain = %q, want %q", got, "a   b")
	}
	if line.Width() != 5 {
		t.Fatalf("Width = %d, want 5", line.Width())
	}

	if got := DisplayCell("a\tb", 2, 4); got != 4 {
		t.Fatalf("DisplayCell = %d, want 4", got)
	}
	if got := RuneIndexAt("a\tb", 3, 4); got != 1 {
		t.Fatalf("RuneIndexAt(3) = %d, want 1", got)
	}
	if got := RuneIndexAt("a\tb", 4, 4); got != 2 {
		t.Fatalf("RuneIndexAt(4) = %d, want 2", got)
	}
}

func TestExpandIndentGuides(t *testing.T) {
	line := Build("    x", nil)
	line.Expand(4, true)
	if got := line.Plain(); got != "   │x" {
		t.Fatalf("Plain = %q, want %q", got, "   │x")
	}
	if line.Width() != 5 {
		t.Fatalf("Width = %d, want 5", line.Width())
	}

	line = Build("\t\tx", nil)
	line.Expand(4, true)
	if got := line.Plain(); got != "   │   │x" {
		t.Fatalf("tab guides = %q", got)
	}
}

func TestExpandControlCharacters(t *testing.T) {
	line := Build("a\x1b[31mb", nil)
	line.Expand(4, false)
	if got := line.Plain(); got != "a^[[31mb" {
		t.Fatalf("Plain = %q", got)
	}
	rendered := line.RenderWindow(0, line.Width())
	if strings.ContainsRune(rendered, 0x1b) {
		t.Fatal("render emitted ESC from buffer content")
	}
}

func TestRenderWindowExactWidth(t *testing.T) {
	line := Build("hello", nil)
	line.Expand(4, false)

	if got := ansi.Strip(line.RenderWindow(0, 10)); got != "hello     " {
		t.Fatalf("window = %q", got)
	}
	if got := ansi.Strip(line.RenderWindow(2, 4)); got != "ll" {
		t.Fatalf("window = %q", got)
	}
	if got := ansi.Strip(line.RenderWindow(8, 10)); got != "  " {
		t.Fatalf("window past end = %q", got)
	}
	if line.RenderWindow(5, 5) != "" {
		t.Fatal("empty window should be empty")
	}
}

func TestWideRuneNotSplit(t *testing.T) {
	line := Build("界a", nil)
	line.Expand(4, false)
	if line.Width() != 3 {
		t.Fatalf("Width = %d, want 3", line.Width())
	}
	wide := ansi.Strip(line.RenderWindow(0, 2))
	if wide != "界" {
		t.Fatalf("window = %q, want 界", wide)
	}
	narrow := ansi.Strip(line.RenderWindow(0, 1))
	if ansi.StringWidth(narrow) != 1 {
		t.Fatalf("window width = %d, want 1 (%q)", ansi.StringWidth(narrow), narrow)
	}
	if strings.Contains(wide, "\x00") || narrow == "界" {
		t.Fatalf("wide rune was split: %q / %q", wide, narrow)
	}
}

func TestDisplayCellRoundTrip(t *testing.T) {
	raw := "a\t界b"
	for i := 0; i <= len([]rune(raw)); i++ {
		cell := DisplayCell(raw, i, 4)
		if got := RuneIndexAt(raw, cell, 4); got != i && i < len([]rune(raw)) {
			t.Fatalf("index %d -> cell %d -> index %d", i, cell, got)
		}
	}
}

func TestWrapExistingSemantics(t *testing.T) {
	tests := []struct {
		name   string
		text   string
		width  int
		expect []string
	}{
		{"short", "hello", 10, []string{"hello"}},
		{"wrap at space", "hello world foo bar", 12, []string{"hello world ", "foo bar"}},
		{"no space break", "abcdefghijklmnop", 5, []string{"abcde", "fghij", "klmno", "p"}},
		{"empty", "", 10, []string{""}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bands := Wrap(tt.text, tt.width)
			if len(bands) != len(tt.expect) {
				t.Fatalf("%d bands, want %d: %v", len(bands), len(tt.expect), bands)
			}
			for i, band := range bands {
				got := tt.text[band[0]:band[1]]
				if got != tt.expect[i] {
					t.Errorf("band %d = %q, want %q", i, got, tt.expect[i])
				}
			}
		})
	}
}

func TestWrapDoesNotSplitWideRune(t *testing.T) {
	text := "a界b"
	bands := Wrap(text, 2)
	if len(bands) != 3 {
		t.Fatalf("bands = %v", bands)
	}
	if got := cutCellRange(text, bands[1][0], bands[1][1]); got != "界" {
		t.Fatalf("wide band = %q", got)
	}
}

func cutCellRange(s string, start, end int) string {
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

func TestFit(t *testing.T) {
	styled := lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Render("hello")
	if got := ansi.StringWidth(Fit(styled, 8)); got != 8 {
		t.Fatalf("Fit width = %d", got)
	}
	if got := ansi.Strip(Fit(styled, 3)); got != "hel" {
		t.Fatalf("Fit truncate = %q", got)
	}
}
