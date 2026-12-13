package render

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Wrap returns the cell intervals of each visual line for width, preserving
// the existing semantics: break after a space when one exists in the second
// half of the window; otherwise hard-break without splitting a wide rune.
func Wrap(expanded string, width int) [][2]int {
	if width <= 0 {
		return [][2]int{{0, ansi.StringWidth(expanded)}}
	}
	if expanded == "" {
		return [][2]int{{0, 0}}
	}

	runes := []rune(expanded)
	starts := make([]int, len(runes))
	widths := make([]int, len(runes))
	col := 0
	for i, r := range runes {
		starts[i] = col
		w := ansi.StringWidth(string(r))
		widths[i] = w
		col += w
	}
	total := col
	if total <= width {
		return [][2]int{{0, total}}
	}

	var bands [][2]int
	start := 0
	for start < total {
		if total-start <= width {
			bands = append(bands, [2]int{start, total})
			break
		}
		limit := start + width
		breakAt := limit

		floor := start + width/2
		for i := len(runes) - 1; i >= 0; i-- {
			if starts[i] < floor {
				break
			}
			if starts[i] >= limit {
				continue
			}
			if runes[i] == ' ' {
				breakAt = starts[i] + 1
				break
			}
		}

		if breakAt == limit {
			for i := range runes {
				if starts[i] < breakAt && starts[i]+widths[i] > breakAt {
					breakAt = starts[i]
					break
				}
			}
		}
		if breakAt <= start {
			breakAt = start + widthsAtStart(starts, widths, start)
			if breakAt <= start {
				breakAt = start + 1
			}
		}
		bands = append(bands, [2]int{start, breakAt})
		start = breakAt
	}
	return bands
}

func widthsAtStart(starts, widths []int, start int) int {
	for i := range starts {
		if starts[i] == start {
			return widths[i]
		}
		if starts[i] > start {
			break
		}
	}
	return 1
}

// StringWidth returns the cell width of s, ignoring ANSI sequences.
func StringWidth(s string) int {
	return ansi.StringWidth(s)
}

// Truncate shortens s to width cells, appending tail when it does not fit.
func Truncate(s string, width int, tail string) string {
	if width <= 0 {
		return ""
	}
	return ansi.Truncate(s, width, tail)
}

// Fit truncates s to width and pads it with spaces to exactly width cells.
func Fit(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if ansi.StringWidth(s) > width {
		s = ansi.Truncate(s, width, "")
	}
	if pad := width - ansi.StringWidth(s); pad > 0 {
		s += strings.Repeat(" ", pad)
	}
	return s
}

// Blank returns a string of n spaces.
func Blank(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.Repeat(" ", n)
}
