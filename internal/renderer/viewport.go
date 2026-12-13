// Package renderer handles viewport scrolling and text rendering.
package renderer

// Viewport tracks the visible region of the text buffer.
type Viewport struct {
	scrollY   int // First visible logical line
	scrollX   int // First visible display cell
	scrollSub int // First visible visual row of scrollY (word wrap)
	width     int // Terminal width
	height    int // Terminal height (content area)
}

// NewViewport creates a viewport with the given dimensions.
func NewViewport(width, height int) *Viewport {
	return &Viewport{
		width:  width,
		height: height,
	}
}

// ScrollY returns the current vertical scroll position.
func (v *Viewport) ScrollY() int {
	return v.scrollY
}

// ScrollX returns the current horizontal scroll position.
func (v *Viewport) ScrollX() int {
	return v.scrollX
}

// ScrollSubRow returns the first visible visual row of the first visible line.
func (v *Viewport) ScrollSubRow() int {
	return v.scrollSub
}

// SetScrollSubRow sets the first visible visual row of the first visible line.
func (v *Viewport) SetScrollSubRow(n int) {
	if n < 0 {
		n = 0
	}
	v.scrollSub = n
}

// Width returns the viewport width.
func (v *Viewport) Width() int {
	return v.width
}

// Height returns the viewport height.
func (v *Viewport) Height() int {
	return v.height
}

// Resize updates the viewport dimensions.
func (v *Viewport) Resize(width, height int) {
	v.width = width
	if v.width < 1 {
		v.width = 1
	}
	v.height = height
	if v.height < 1 {
		v.height = 1
	}
}

// EnsureVisible adjusts scroll so that (line, col) is visible in the viewport.
func (v *Viewport) EnsureVisible(line, col int) {
	v.EnsureVisibleWithMargin(line, col, 0)
}

// EnsureVisibleWithMargin adjusts scroll so that (line, col) is visible,
// keeping margin lines above and below when the content is taller than the view.
func (v *Viewport) EnsureVisibleWithMargin(line, col, margin int) {
	if margin < 0 {
		margin = 0
	}
	if margin*2 >= v.height {
		margin = 0
	}

	top := v.scrollY + margin
	bottom := v.scrollY + v.height - 1 - margin
	if line < top {
		v.scrollY = line - margin
	}
	if line > bottom {
		v.scrollY = line - v.height + 1 + margin
	}
	if v.scrollY < 0 {
		v.scrollY = 0
	}
	v.scrollSub = 0

	if col < v.scrollX {
		v.scrollX = col
	}
	if col >= v.scrollX+v.width {
		v.scrollX = col - v.width + 1
	}
	if v.scrollX < 0 {
		v.scrollX = 0
	}
}

// ScrollUp scrolls up by n lines.
func (v *Viewport) ScrollUp(n int) {
	v.scrollY -= n
	if v.scrollY < 0 {
		v.scrollY = 0
	}
	v.scrollSub = 0
}

// ScrollDown scrolls down by n lines.
func (v *Viewport) ScrollDown(n int) {
	v.scrollY += n
	v.scrollSub = 0
}

// ScrollTo sets the scroll position.
func (v *Viewport) ScrollTo(line, col int) {
	v.scrollY = line
	v.scrollX = col
	if v.scrollY < 0 {
		v.scrollY = 0
	}
	if v.scrollX < 0 {
		v.scrollX = 0
	}
	v.scrollSub = 0
}
