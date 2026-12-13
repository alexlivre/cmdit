package tabs

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/alexlivre/cmdit/internal/render"
)

// SplitDirection indicates the layout orientation.
type SplitDirection int

const (
	SplitHorizontal SplitDirection = iota
	SplitVertical
)

// SplitContainer holds two TabManagers in a split layout.
// When right is nil, it acts as a single pane.
type SplitContainer struct {
	left       *TabManager
	right      *TabManager // nil means single pane
	activeSide int         // 0 = left/top, 1 = right/bottom
	direction  SplitDirection
	ratio      float64 // 0.0 to 1.0, portion for left/top
	width      int
	height     int

	borderStyle    lipgloss.Style
	activeBorder   lipgloss.Style
	inactiveBorder lipgloss.Style
}

// NewSplit creates a SplitContainer with two TabManagers.
func NewSplit(left, right *TabManager, direction SplitDirection) *SplitContainer {
	return &SplitContainer{
		left:           left,
		right:          right,
		activeSide:     0,
		direction:      direction,
		ratio:          0.5,
		borderStyle:    lipgloss.NewStyle().Foreground(lipgloss.Color("240")),
		activeBorder:   lipgloss.NewStyle().Foreground(lipgloss.Color("214")),
		inactiveBorder: lipgloss.NewStyle().Foreground(lipgloss.Color("237")),
	}
}

// NewSingle creates a SplitContainer with a single TabManager (no split).
func NewSingle(tm *TabManager) *SplitContainer {
	return &SplitContainer{
		left:           tm,
		right:          nil,
		activeSide:     0,
		direction:      SplitHorizontal,
		ratio:          0.5,
		borderStyle:    lipgloss.NewStyle().Foreground(lipgloss.Color("240")),
		activeBorder:   lipgloss.NewStyle().Foreground(lipgloss.Color("214")),
		inactiveBorder: lipgloss.NewStyle().Foreground(lipgloss.Color("237")),
	}
}

// HasSplit returns true if there is a right pane.
func (s *SplitContainer) HasSplit() bool {
	return s.right != nil
}

// Split creates a right pane from the current left pane and a new TabManager.
func (s *SplitContainer) Split(direction SplitDirection) {
	if s.right != nil {
		return
	}
	s.direction = direction
	s.right = New()
	s.ratio = 0.5
}

// Init implements tea.Model.
func (s *SplitContainer) Init() tea.Cmd {
	cmds := []tea.Cmd{s.left.Init(), autoSaveTick()}
	if s.right != nil {
		cmds = append(cmds, s.right.Init())
	}
	return tea.Batch(cmds...)
}

// Update implements tea.Model.
func (s *SplitContainer) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case autoSaveMsg:
		s.left.AutoSaveAll()
		if s.right != nil {
			s.right.AutoSaveAll()
		}
		return s, autoSaveTick()

	case tea.WindowSizeMsg:
		return s.handleResize(msg)

	case tea.MouseMsg:
		return s.handleMouse(msg)

	case tea.KeyMsg:
		return s.handleKey(msg)
	}

	if s.right == nil {
		return s.delegateLeft(msg)
	}
	if s.activeSide == 0 {
		return s.delegateLeft(msg)
	}
	return s.delegateRight(msg)
}

func (s *SplitContainer) delegateLeft(msg tea.Msg) (tea.Model, tea.Cmd) {
	newLeft, cmd := s.left.Update(msg)
	if lm, ok := newLeft.(*TabManager); ok {
		s.left = lm
	}
	if s.left.QuitRequested() {
		s.shutdownAll()
		return s, tea.Quit
	}
	return s, cmd
}

func (s *SplitContainer) delegateRight(msg tea.Msg) (tea.Model, tea.Cmd) {
	newRight, cmd := s.right.Update(msg)
	if rm, ok := newRight.(*TabManager); ok {
		s.right = rm
	}
	if s.right.QuitRequested() {
		s.shutdownAll()
		return s, tea.Quit
	}
	return s, cmd
}

func (s *SplitContainer) handleResize(msg tea.WindowSizeMsg) (tea.Model, tea.Cmd) {
	s.width = msg.Width
	s.height = msg.Height

	if s.right == nil {
		return s.delegateLeft(tea.WindowSizeMsg{Width: msg.Width, Height: msg.Height})
	}

	leftW, leftH, rightW, rightH := s.calculateSizes()
	cmds := make([]tea.Cmd, 0, 2)

	newLeft, cmdL := s.left.Update(tea.WindowSizeMsg{Width: leftW, Height: leftH})
	if lm, ok := newLeft.(*TabManager); ok {
		s.left = lm
	}
	cmds = append(cmds, cmdL)

	newRight, cmdR := s.right.Update(tea.WindowSizeMsg{Width: rightW, Height: rightH})
	if rm, ok := newRight.(*TabManager); ok {
		s.right = rm
	}
	cmds = append(cmds, cmdR)

	return s, tea.Batch(cmds...)
}

// View implements tea.Model.
func (s *SplitContainer) View() string {
	if s.right == nil {
		return s.left.View()
	}
	if s.width == 0 || s.height == 0 {
		return ""
	}

	leftW, leftH, rightW, rightH := s.calculateSizes()
	leftView := constrainView(s.left.View(), leftW, leftH)
	rightView := constrainView(s.right.View(), rightW, rightH)

	if s.direction == SplitHorizontal {
		return s.renderHorizontal(leftView, rightView, leftW, leftH, rightW, rightH)
	}
	return s.renderVertical(leftView, rightView, leftW, leftH, rightW, rightH)
}

// renderHorizontal renders left-right split with a vertical border.
func (s *SplitContainer) renderHorizontal(left, right string, leftW, leftH, rightW, rightH int) string {
	leftLines := splitLines(left, leftH)
	rightLines := splitLines(right, rightH)

	borderChar := "│"
	if s.activeSide == 0 {
		borderChar = s.activeBorder.Render("│")
	} else {
		borderChar = s.inactiveBorder.Render("│")
	}

	var result []string
	maxLines := max(leftH, rightH)
	for i := 0; i < maxLines; i++ {
		leftLine := ""
		rightLine := ""
		if i < len(leftLines) {
			leftLine = render.Fit(leftLines[i], leftW)
		} else {
			leftLine = render.Blank(leftW)
		}
		if i < len(rightLines) {
			rightLine = render.Fit(rightLines[i], rightW)
		} else {
			rightLine = render.Blank(rightW)
		}
		result = append(result, leftLine+borderChar+rightLine)
	}

	return lipgloss.JoinVertical(lipgloss.Left, result...)
}

// renderVertical renders top-bottom split with a horizontal border.
func (s *SplitContainer) renderVertical(top, bottom string, topW, topH, bottomW, bottomH int) string {
	topLines := splitLines(top, topH)
	bottomLines := splitLines(bottom, bottomH)

	border := strings.Repeat("─", topW)
	if s.activeSide == 0 {
		border = s.activeBorder.Render(border)
	} else {
		border = s.inactiveBorder.Render(border)
	}

	var result []string
	result = append(result, topLines...)
	result = append(result, border)
	result = append(result, bottomLines...)

	return lipgloss.JoinVertical(lipgloss.Left, result...)
}

// calculateSizes determines the dimensions for left and right sides.
func (s *SplitContainer) calculateSizes() (int, int, int, int) {
	if s.direction == SplitHorizontal {
		leftW := int(float64(s.width-1) * s.ratio)
		if leftW < 5 {
			leftW = 5
		}
		rightW := s.width - 1 - leftW
		if rightW < 5 {
			rightW = 5
			leftW = s.width - 1 - rightW
		}
		return leftW, s.height, rightW, s.height
	}

	topH := int(float64(s.height-1) * s.ratio)
	if topH < 3 {
		topH = 3
	}
	bottomH := s.height - 1 - topH
	if bottomH < 3 {
		bottomH = 3
		topH = s.height - 1 - bottomH
	}
	return s.width, topH, s.width, bottomH
}

// handleKey processes split management keys.
func (s *SplitContainer) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	if key == "ctrl+\\" {
		if s.right == nil {
			s.Split(SplitHorizontal)
			resizeModel, resizeCmd := s.handleResize(tea.WindowSizeMsg{Width: s.width, Height: s.height})
			s = resizeModel.(*SplitContainer)
			return s, tea.Batch(s.left.Init(), s.right.Init(), resizeCmd)
		}
		s.activeSide = 1 - s.activeSide
		return s, nil
	}

	if s.right == nil {
		return s.delegateLeft(msg)
	}
	if s.activeSide == 0 {
		return s.delegateLeft(msg)
	}
	return s.delegateRight(msg)
}

// handleMouse processes mouse events for clicking between splits.
func (s *SplitContainer) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if s.right != nil && msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
		leftW, _, _, _ := s.calculateSizes()
		if msg.X <= leftW {
			s.activeSide = 0
		} else {
			s.activeSide = 1
		}
	}

	if s.right == nil || s.activeSide == 0 {
		return s.delegateLeft(msg)
	}
	return s.delegateRight(msg)
}

// Shutdown releases both panes.
func (s *SplitContainer) Shutdown() {
	s.left.Shutdown()
	if s.right != nil {
		s.right.Shutdown()
	}
}

func (s *SplitContainer) shutdownAll() {
	s.Shutdown()
}

// --- Helpers ---

func splitLines(s string, maxLines int) []string {
	lines := strings.Split(s, "\n")
	if len(lines) > maxLines {
		lines = lines[:maxLines]
	}
	for len(lines) < maxLines {
		lines = append(lines, "")
	}
	return lines
}

func constrainView(view string, width, height int) string {
	lines := strings.Split(view, "\n")

	constrained := make([]string, 0, height)
	for _, line := range lines {
		if len(constrained) >= height {
			break
		}
		constrained = append(constrained, render.Fit(line, width))
	}
	for len(constrained) < height {
		constrained = append(constrained, render.Blank(width))
	}

	return lipgloss.JoinVertical(lipgloss.Left, constrained...)
}
