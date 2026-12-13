// Package tabs implements tab management for the cmdit editor.
package tabs

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/alexlivre/cmdit/internal/editor"
	"github.com/alexlivre/cmdit/internal/render"
)

// Tab wraps an editor model with display metadata.
type Tab struct {
	Editor *editor.Model
	Name   string // display name (filename or "[new]")
}

// TabManager manages multiple editor tabs and implements tea.Model.
type TabManager struct {
	tabs      []*Tab
	activeIdx int
	width     int
	height    int

	quitConfirm bool
	quitError   string
	quitRequest bool

	tabBarStyle      lipgloss.Style
	tabActiveStyle   lipgloss.Style
	tabInactiveStyle lipgloss.Style
	tabModifiedDot   lipgloss.Style
}

// New creates a new TabManager with one empty tab.
func New() *TabManager {
	tm := newTabManager()
	tm.addTab(editor.New())
	tm.activeIdx = 0
	return tm
}

// NewWithFile creates a TabManager and opens the given file in the first tab.
func NewWithFile(path string) (*TabManager, error) {
	tm := newTabManager()
	m, err := editor.NewWithFile(path)
	tm.addTab(m)
	tm.activeIdx = 0
	return tm, err
}

// NewWithOptions creates the container for the CLI, opening one tab per file.
func NewWithOptions(files []string) *SplitContainer {
	if len(files) == 0 {
		return NewSingle(New())
	}
	tm := newTabManager()
	for _, path := range files {
		m, _ := editor.NewWithFile(path)
		tm.addTab(m)
	}
	tm.activeIdx = 0
	return NewSingle(tm)
}

func newTabManager() *TabManager {
	return &TabManager{
		tabs:             make([]*Tab, 0),
		activeIdx:        0,
		width:            80,
		height:           24,
		tabBarStyle:      lipgloss.NewStyle().Background(lipgloss.Color("237")),
		tabActiveStyle:   lipgloss.NewStyle().Background(lipgloss.Color("240")).Foreground(lipgloss.Color("15")).Padding(0, 1),
		tabInactiveStyle: lipgloss.NewStyle().Background(lipgloss.Color("237")).Foreground(lipgloss.Color("246")).Padding(0, 1),
		tabModifiedDot:   lipgloss.NewStyle().Foreground(lipgloss.Color("214")),
	}
}

// addTab appends a new tab to the manager.
func (tm *TabManager) addTab(m *editor.Model) {
	name := filepath.Base(m.Filename())
	if name == "" || name == "." {
		name = "[new]"
	}
	tm.tabs = append(tm.tabs, &Tab{Editor: m, Name: name})
	tm.resizeEditor(m)
}

func (tm *TabManager) resizeEditor(m *editor.Model) {
	if tm.width <= 0 || tm.height <= 0 {
		return
	}
	m.Update(tea.WindowSizeMsg{Width: tm.width, Height: tm.height - 1})
}

// activeTab returns the currently active tab.
func (tm *TabManager) activeTab() *Tab {
	if tm.activeIdx < 0 || tm.activeIdx >= len(tm.tabs) {
		return nil
	}
	return tm.tabs[tm.activeIdx]
}

// Init implements tea.Model. Every tab starts its async LSP so opening many
// files never blocks the first frame and inactive tabs are diagnosed too.
func (tm *TabManager) Init() tea.Cmd {
	cmds := make([]tea.Cmd, 0, len(tm.tabs))
	for _, t := range tm.tabs {
		cmds = append(cmds, t.Editor.Init())
	}
	return tea.Batch(cmds...)
}

// Update implements tea.Model.
func (tm *TabManager) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		tm.width = msg.Width
		tm.height = msg.Height
		editorHeight := msg.Height - 1
		for _, t := range tm.tabs {
			t.Editor.Update(tea.WindowSizeMsg{Width: msg.Width, Height: editorHeight})
		}
		return tm, nil

	case tea.MouseMsg:
		if msg.Y > 0 {
			msg.Y--
		} else {
			return tm, nil
		}
		return tm.delegateToEditor(msg)

	case tea.KeyMsg:
		if tm.quitConfirm {
			return tm.handleQuitConfirm(msg)
		}
		return tm.handleKey(msg)
	}

	return tm.delegateToEditor(msg)
}

// delegateToEditor passes a message to the active editor and handles close requests.
func (tm *TabManager) delegateToEditor(msg tea.Msg) (tea.Model, tea.Cmd) {
	tab := tm.activeTab()
	if tab == nil {
		return tm, nil
	}

	newEditor, cmd := tab.Editor.Update(msg)
	if newEditor != nil {
		if ed, ok := newEditor.(*editor.Model); ok {
			tm.tabs[tm.activeIdx].Editor = ed
			tm.tabs[tm.activeIdx].Name = tm.tabName(ed)
			if ed.CloseRequested() {
				return tm.closeTabHelper(tm.activeIdx)
			}
		}
	}
	return tm, cmd
}

// View implements tea.Model.
func (tm *TabManager) View() string {
	if tm.quitConfirm {
		return lipgloss.Place(tm.width, tm.height, lipgloss.Center, lipgloss.Center,
			tm.renderQuitConfirm())
	}

	tabBar := tm.renderTabBar()
	tab := tm.activeTab()
	var content string
	if tab != nil {
		content = tab.Editor.View()
	}
	return lipgloss.JoinVertical(lipgloss.Left, tabBar, content)
}

func (tm *TabManager) renderQuitConfirm() string {
	style := lipgloss.NewStyle().Background(lipgloss.Color("240")).Padding(1, 2)
	btn := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("214"))
	text := "Unsaved changes in one or more tabs."
	if tm.quitError != "" {
		text += "\n" + tm.quitError
	}
	text += "\n\n" + btn.Render("[S] Save All") + "  [D] Discard  [C] Cancel"
	return style.Render(text)
}

// renderTabBar draws the tab bar at the top, measured in cells.
func (tm *TabManager) renderTabBar() string {
	width := tm.width
	if width <= 0 {
		return ""
	}
	if len(tm.tabs) == 0 {
		return tm.tabBarStyle.Render(render.Blank(width))
	}

	labels := make([]string, len(tm.tabs))
	for i, t := range tm.tabs {
		name := truncateCells(t.Name, 20)
		if t.Editor.Modified() {
			name = "● " + name
		}
		if i == tm.activeIdx {
			name += " ×"
			labels[i] = tm.tabActiveStyle.Render(name)
		} else {
			labels[i] = tm.tabInactiveStyle.Render(name)
		}
	}

	bar := strings.Join(labels, " ")
	if render.StringWidth(bar) <= width {
		return tm.tabBarStyle.Render(render.Fit(bar, width))
	}

	visible := make(map[int]bool)
	visible[tm.activeIdx] = true

	fits := func() bool {
		total := 0
		count := 0
		for i := range tm.tabs {
			if visible[i] {
				total += render.StringWidth(labels[i])
				count++
			}
		}
		if count > 1 {
			total += count - 1
		}
		hidden := len(tm.tabs) - count
		if hidden > 0 {
			total += 1 + render.StringWidth(fmt.Sprintf("+%d", hidden))
		}
		return total <= width
	}

	for !fits() {
		added := false
		for distance := 1; distance < len(tm.tabs); distance++ {
			for _, idx := range []int{tm.activeIdx - distance, tm.activeIdx + distance} {
				if idx < 0 || idx >= len(tm.tabs) || visible[idx] {
					continue
				}
				visible[idx] = true
				if fits() {
					added = true
					break
				}
				visible[idx] = false
			}
			if added {
				break
			}
		}
		if !added {
			break
		}
	}

	var parts []string
	for i := range tm.tabs {
		if visible[i] {
			parts = append(parts, labels[i])
		}
	}
	if hidden := len(tm.tabs) - len(parts); hidden > 0 {
		parts = append(parts, tm.tabInactiveStyle.Render(fmt.Sprintf("+%d", hidden)))
	}

	bar = strings.Join(parts, " ")
	bar = render.Truncate(bar, width, "")
	return tm.tabBarStyle.Render(render.Fit(bar, width))
}

func truncateCells(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if render.StringWidth(s) <= width {
		return s
	}
	if width == 1 {
		return "…"
	}
	return render.Truncate(s, width-1, "") + "…"
}

// handleKey processes tab management keys before delegating to the editor.
func (tm *TabManager) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	tab := tm.activeTab()
	if tab != nil && tab.Editor.CurrentMode() != editor.ModeNormal &&
		tab.Editor.CurrentMode() != editor.ModeWelcome {
		return tm.delegateToEditor(msg)
	}

	switch {
	case key == "ctrl+t":
		tm.newTab()
		return tm, tm.activeTab().Editor.Init()

	case key == "ctrl+w":
		return tm.closeCurrentTab()

	case key == "ctrl+q":
		if tm.anyModified() {
			tm.quitConfirm = true
			tm.quitError = ""
			return tm, nil
		}
		tm.shutdownAll()
		tm.saveRecentOnce()
		tm.quitRequest = true
		return tm, tea.Quit

	case key == "f7":
		tm.prevTab()
		return tm, nil

	case key == "f8":
		tm.nextTab()
		return tm, nil

	case len(key) == 6 && strings.HasPrefix(key, "ctrl+") && key[5] >= '1' && key[5] <= '9':
		idx := int(key[5] - '1')
		if idx < len(tm.tabs) {
			tm.activeIdx = idx
		}
		return tm, nil
	}

	return tm.delegateToEditor(msg)
}

func (tm *TabManager) handleQuitConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "s", "S":
		for i, t := range tm.tabs {
			if t.Editor.Modified() && t.Editor.Filename() == "" {
				// An unnamed buffer needs Save As; hand control back to it.
				tm.quitConfirm = false
				tm.quitError = ""
				tm.activeIdx = i
				t.Editor.Save()
				return tm, nil
			}
		}
		for _, t := range tm.tabs {
			if t.Editor.Modified() {
				t.Editor.Save()
			}
		}
		if tm.anyModified() {
			tm.quitError = "Save failed; fix the error or discard."
			return tm, nil
		}
		tm.shutdownAll()
		tm.saveRecentOnce()
		tm.quitConfirm = false
		tm.quitRequest = true
		return tm, tea.Quit
	case "d", "D", "n", "N":
		tm.shutdownAll()
		tm.saveRecentOnce()
		tm.quitConfirm = false
		tm.quitRequest = true
		return tm, tea.Quit
	case "c", "C", "esc":
		tm.quitConfirm = false
		tm.quitError = ""
		return tm, nil
	}
	return tm, nil
}

func (tm *TabManager) anyModified() bool {
	for _, t := range tm.tabs {
		if t.Editor.Modified() {
			return true
		}
	}
	return false
}

// newTab creates a new empty tab and switches to it.
func (tm *TabManager) newTab() {
	m := editor.New()
	tm.addTab(m)
	tm.activeIdx = len(tm.tabs) - 1
}

// closeCurrentTab closes the active tab, with confirmation if modified.
func (tm *TabManager) closeCurrentTab() (tea.Model, tea.Cmd) {
	if len(tm.tabs) == 0 {
		tm.quitRequest = true
		return tm, tea.Quit
	}
	tab := tm.tabs[tm.activeIdx]
	if tab.Editor.Modified() {
		tab.Editor.ConfirmCloseTabMode()
		return tm, nil
	}
	return tm.closeTabHelper(tm.activeIdx)
}

// closeTabHelper closes the tab at the given index.
func (tm *TabManager) closeTabHelper(idx int) (tea.Model, tea.Cmd) {
	if idx < 0 || idx >= len(tm.tabs) {
		return tm, nil
	}

	tm.saveRecentOnce()
	tm.tabs[idx].Editor.Shutdown()
	tm.tabs = append(tm.tabs[:idx], tm.tabs[idx+1:]...)

	if len(tm.tabs) == 0 {
		tm.shutdownAll()
		tm.quitRequest = true
		return tm, tea.Quit
	}
	if tm.activeIdx >= len(tm.tabs) {
		tm.activeIdx = len(tm.tabs) - 1
	}
	return tm, nil
}

// AutoSaveAll saves every dirty tab that allows autosave.
func (tm *TabManager) AutoSaveAll() {
	for _, t := range tm.tabs {
		t.Editor.AutoSave()
	}
}

// Shutdown releases every editor's language server.
func (tm *TabManager) Shutdown() {
	for _, t := range tm.tabs {
		t.Editor.Shutdown()
	}
}

// QuitRequested reports whether the manager has asked the container to quit.
func (tm *TabManager) QuitRequested() bool {
	return tm.quitRequest
}

func (tm *TabManager) shutdownAll() {
	tm.Shutdown()
}

func (tm *TabManager) saveRecentOnce() {
	var target *editor.Model
	if tab := tm.activeTab(); tab != nil {
		target = tab.Editor
	} else if len(tm.tabs) > 0 {
		target = tm.tabs[0].Editor
	}
	if target == nil {
		return
	}
	for _, t := range tm.tabs {
		if name := t.Editor.Filename(); name != "" {
			target.AddRecentFile(name)
		}
	}
	target.SaveRecentFiles()
}

// nextTab switches to the next tab (wraps around).
func (tm *TabManager) nextTab() {
	if len(tm.tabs) == 0 {
		return
	}
	tm.activeIdx = (tm.activeIdx + 1) % len(tm.tabs)
}

// prevTab switches to the previous tab (wraps around).
func (tm *TabManager) prevTab() {
	if len(tm.tabs) == 0 {
		return
	}
	tm.activeIdx--
	if tm.activeIdx < 0 {
		tm.activeIdx = len(tm.tabs) - 1
	}
}

// tabName returns the display name for a tab.
func (tm *TabManager) tabName(m *editor.Model) string {
	name := filepath.Base(m.Filename())
	if name == "" || name == "." {
		return "[new]"
	}
	return name
}

// ActiveEditor returns the currently active editor (for external access).
func (tm *TabManager) ActiveEditor() *editor.Model {
	tab := tm.activeTab()
	if tab == nil {
		return nil
	}
	return tab.Editor
}

// autosaveTick schedules the container-level autosave.
type autoSaveMsg struct{}

func autoSaveTick() tea.Cmd {
	return tea.Tick(30*time.Second, func(time.Time) tea.Msg {
		return autoSaveMsg{}
	})
}
