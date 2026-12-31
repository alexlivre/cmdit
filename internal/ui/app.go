// Package ui implements cmdit's OpenTUI flexbox UI/UX engine supporting Linux
// and Windows terminals with truecolor syntax highlighting, tabs, splits,
// collapsible file explorer, floating modals, mouse hit-testing, and hardware cursor.
package ui

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/alexb/cmdit/internal/editor"
	"github.com/alexb/cmdit/internal/highlight"
	"github.com/alexb/cmdit/internal/opentui"
	"github.com/alexb/cmdit/internal/term"
)

// Hit-test ID ranges for OpenTUI mouse interaction.
const (
	hitTabBase      uint32 = 100
	hitTabNew       uint32 = 250
	hitExplorerBase uint32 = 300
	hitPaneLeft     uint32 = 600
	hitPaneRight    uint32 = 601
)

// TabItem wraps an editor.Model in a tab.
type TabItem struct {
	Editor *editor.Model
	Name   string
}

// Pane holds a tab strip + active editor state (left/right split pane).
type Pane struct {
	Tabs   []*TabItem
	Active int
}

func newPane(m *editor.Model) *Pane {
	return &Pane{
		Tabs:   []*TabItem{{Editor: m, Name: tabDisplayName(m)}},
		Active: 0,
	}
}

func (p *Pane) current() *TabItem {
	if p == nil || len(p.Tabs) == 0 {
		return nil
	}
	if p.Active < 0 {
		p.Active = 0
	}
	if p.Active >= len(p.Tabs) {
		p.Active = len(p.Tabs) - 1
	}
	return p.Tabs[p.Active]
}

func tabDisplayName(m *editor.Model) string {
	f := m.Filename()
	if f == "" {
		return "[new]"
	}
	return filepath.Base(f)
}

// App is the OpenTUI-powered cmdit application.
type App struct {
	lib       *opentui.Library
	ctx       *opentui.Context
	sess      *opentui.Session
	clipSvc   *opentui.ClipboardService
	root      opentui.Handle
	width     int
	height    int
	lastTitle string

	left         *Pane
	right        *Pane
	activeSide   int // 0=left, 1=right
	explorer     *Explorer
	showExplorer bool
	showHelp     bool
	explorerHas  bool // true when focus is in explorer sidebar
	shouldQuit   bool
	notice       string
	noticeUntil  time.Time
}

// NewApp initializes the OpenTUI engine, session, clipboard service, and editor tabs.
func NewApp(files []string, initialLine int, themeOverride string, readOnly bool) (*App, error) {
	lib, err := opentui.Load()
	if err != nil {
		return nil, err
	}
	ctx, err := lib.NewContext(8192, 250000)
	if err != nil {
		return nil, err
	}
	sess, err := ctx.NewSession(opentui.SessionConfig{})
	if err != nil {
		_ = ctx.Destroy()
		return nil, err
	}

	app := &App{
		lib:      lib,
		ctx:      ctx,
		sess:     sess,
		explorer: NewExplorer(""),
		width:    80,
		height:   24,
	}

	// Best-effort native host clipboard (Wayland / X11 / Win32 / Cocoa).
	if cs, err := ctx.NewClipboardService(); err == nil {
		app.clipSvc = cs
	}

	// Build initial tab(s).
	if len(files) == 0 {
		m := editor.New()
		app.wireEditor(m, themeOverride, readOnly)
		app.left = newPane(m)
	} else {
		p := &Pane{}
		for i, f := range files {
			m, err := editor.NewWithFile(f)
			if err != nil {
				m = editor.New()
				m.ShowNotice(fmt.Sprintf("Open error: %v", err))
			}
			app.wireEditor(m, themeOverride, readOnly)
			if i == 0 && initialLine > 0 {
				m.SetCursorPos(initialLine-1, 0)
			}
			p.Tabs = append(p.Tabs, &TabItem{Editor: m, Name: tabDisplayName(m)})
		}
		app.left = p
	}

	if active := app.activeEditor(); active != nil {
		app.showExplorer = active.Config().ShowExplorer
	}

	return app, nil
}

func (a *App) wireEditor(m *editor.Model, themeOverride string, readOnly bool) {
	if themeOverride != "" {
		m.SetTheme(themeOverride)
	}
	if readOnly {
		m.SetReadOnly(true)
	}
	// Wire OpenTUI native clipboard + OSC52 fallback into editor's clipboard.
	if a.clipSvc != nil {
		m.Clipboard().SetSystemProvider(
			func() (string, error) {
				return a.clipSvc.Read(300 * time.Millisecond)
			},
			func(text string) error {
				err := a.clipSvc.Write(text, 300*time.Millisecond)
				if err != nil && a.sess != nil {
					_, _ = a.sess.WriteClipboardOSC52(text)
				}
				return err
			},
		)
	}
}

// Destroy releases all OpenTUI native resources cleanly.
func (a *App) Destroy() {
	if a.clipSvc != nil {
		a.clipSvc.Destroy()
		a.clipSvc = nil
	}
	if a.sess != nil {
		_ = a.sess.Cancel()
		_ = a.sess.Destroy()
		a.sess = nil
	}
	if a.ctx != nil {
		_ = a.ctx.Destroy()
		a.ctx = nil
	}
}

func (a *App) activePane() *Pane {
	if a.activeSide == 1 && a.right != nil {
		return a.right
	}
	return a.left
}

func (a *App) activeEditor() *editor.Model {
	if tab := a.activePane().current(); tab != nil {
		return tab.Editor
	}
	return nil
}

func (a *App) setNotice(msg string) {
	a.notice = msg
	a.noticeUntil = time.Now().Add(4 * time.Second)
}

func (a *App) currentPalette() highlight.ThemePalette {
	if ed := a.activeEditor(); ed != nil {
		return ed.Highlighter().Palette()
	}
	return highlight.GetPalette(highlight.ThemeDark)
}

// Run launches cmdit interactively on Linux or Windows using OpenTUI as the
// primary rendering, layout, input, mouse, and clipboard engine.
func (a *App) Run() error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	raw, err := term.EnterRaw()
	if err != nil {
		return fmt.Errorf("enter raw terminal mode: %w", err)
	}
	defer func() {
		raw.Restore()
		a.lib.FlushTerminalInput()
	}()

	sz := term.GetSize()
	a.width, a.height = sz.Width, sz.Height
	if a.width < 20 {
		a.width = 20
	}
	if a.height < 6 {
		a.height = 6
	}

	if err := a.sess.AttachRendererWithEnv(uint32(a.width), uint32(a.height), term.HostEnv()); err != nil {
		return fmt.Errorf("attach OpenTUI renderer: %w", err)
	}

	termFlags := opentui.TerminalAlternateScreen | opentui.TerminalMouse | opentui.TerminalClearOnClose | opentui.TerminalReplySentinel
	if err := a.sess.SetupTerminal(termFlags, 0); err != nil {
		return fmt.Errorf("setup OpenTUI terminal: %w", err)
	}
	_ = a.sess.SetInputExpect(opentui.InputExpectReplies | opentui.InputExpectSentinel)

	// Advance terminal setup state machine until output packets finish publishing so the
	// first renderFrame() does not fail with OT_INVALID_PHASE (still in SETTING_UP).
	now := func() uint64 { return uint64(time.Now().UnixNano()) }
	setupDeadline := time.Now().Add(250 * time.Millisecond)
	for time.Now().Before(setupDeadline) {
		res, err := a.sess.Pump(now(), 32)
		_ = a.drainStdout()
		if err != nil || res.Status == opentui.PumpIdle || res.Status == opentui.PumpClosed {
			break
		}
		if res.Status == opentui.PumpWaitUntil && res.DeadlineNS > 0 {
			if ts := now(); res.DeadlineNS > ts {
				wait := time.Duration(res.DeadlineNS - ts)
				if wait > 50*time.Millisecond {
					wait = 50 * time.Millisecond
				}
				time.Sleep(wait)
			}
		}
	}

	defer func() {
		// Graceful terminal restoration through OpenTUI before restoring termios/console.
		_ = a.sess.Close()
		deadline := time.Now().Add(400 * time.Millisecond)
		for time.Now().Before(deadline) {
			res, err := a.sess.Pump(now(), 32)
			_ = a.drainStdout()
			if err != nil || res.Status == opentui.PumpClosed || res.Status == opentui.PumpIdle {
				break
			}
			time.Sleep(5 * time.Millisecond)
		}
	}()

	done := make(chan struct{})
	defer close(done)

	resizeCh := term.WatchResize(done)
	stdinCh := make(chan []byte, 64)
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := os.Stdin.Read(buf)
			if n > 0 {
				cp := make([]byte, n)
				copy(cp, buf[:n])
				select {
				case stdinCh <- cp:
				case <-done:
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()

	autoSave := time.NewTicker(30 * time.Second)
	defer autoSave.Stop()

	frameTick := time.NewTicker(16 * time.Millisecond)
	defer frameTick.Stop()

	dirty := true
	var inputDeadline uint64
	var pendingInput []byte

	for !a.shouldQuit {
		// Render frame if dirty; keep dirty=true if the session is still transitioning phases.
		if dirty {
			a.updateWindowTitle()
			if err := a.renderFrame(false); err == nil {
				_ = a.drainStdout()
				dirty = false
			}
		}

		select {
		case sz := <-resizeCh:
			if sz.Width > 0 && sz.Height > 0 && (sz.Width != a.width || sz.Height != a.height) {
				a.width, a.height = sz.Width, sz.Height
				_ = a.sess.Resize(uint32(a.width), uint32(a.height))
				dirty = true
			}

		case data := <-stdinCh:
			pendingInput = append(pendingInput, data...)
			events, consumed, dl, err := a.sess.FeedInput(pendingInput, now())
			if err == nil {
				if consumed >= len(pendingInput) {
					pendingInput = pendingInput[:0]
				} else if consumed > 0 {
					pendingInput = pendingInput[consumed:]
				}
				inputDeadline = dl
				for _, ev := range events {
					if a.handleInputEvent(ev) {
						dirty = true
					}
				}
			}

		case <-autoSave.C:
			for _, pane := range []*Pane{a.left, a.right} {
				if pane == nil {
					continue
				}
				for _, tab := range pane.Tabs {
					ed := tab.Editor
					if ed.Modified() && ed.Filename() != "" && ed.CurrentMode() == editor.ModeNormal && ed.Config().AutoSaveEnabled && !ed.ReadOnly() {
						ed.Save()
						dirty = true
					}
				}
			}

		case <-frameTick.C:
			ts := now()
			if inputDeadline != 0 && ts >= inputDeadline {
				events, _, dl, err := a.sess.FeedInput(nil, ts)
				if err == nil {
					inputDeadline = dl
					for _, ev := range events {
						if a.handleInputEvent(ev) {
							dirty = true
						}
					}
				}
			}
			if a.notice != "" && time.Now().After(a.noticeUntil) {
				a.notice = ""
				dirty = true
			}
			_, _ = a.sess.Pump(ts, 8)
			_ = a.drainStdout()
		}
	}

	// Persist recent files across all open tabs on clean exit.
	for _, pane := range []*Pane{a.left, a.right} {
		if pane == nil {
			continue
		}
		for _, tab := range pane.Tabs {
			tab.Editor.SaveRecentFiles()
		}
	}

	return nil
}

// RenderHeadless renders one complete OpenTUI scene frame into an ANSI byte slice
// without attaching a real TTY (used for automated tests and smoke checks).
func (a *App) RenderHeadless(width, height int) ([]byte, error) {
	a.width, a.height = width, height
	if err := a.sess.AttachRenderer(uint32(width), uint32(height), false); err != nil {
		return nil, err
	}
	if err := a.renderFrame(true); err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := a.sess.DrainAll(func(chunk []byte) error {
		out.Write(chunk)
		return nil
	}); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func (a *App) drainStdout() error {
	return a.sess.DrainAll(func(chunk []byte) error {
		_, err := os.Stdout.Write(chunk)
		return err
	})
}

func (a *App) updateWindowTitle() {
	ed := a.activeEditor()
	if ed == nil {
		return
	}
	name := tabDisplayName(ed)
	dot := ""
	if ed.Modified() {
		dot = "● "
	}
	title := fmt.Sprintf("%s%s — cmdit", dot, name)
	if title != a.lastTitle {
		a.lastTitle = title
		_ = a.sess.SetTitle(title)
	}
}

// --- Input Dispatch ---

func (a *App) handleInputEvent(ev opentui.InputEvent) bool {
	switch ev.Kind {
	case opentui.InputReply:
		if len(ev.Raw) > 0 {
			_ = a.sess.SendCapabilityResponse(ev.Raw)
			// Per OpenTUI ABI v2: clear SENTINEL/REPLIES once the DA1 reply (CSI ? ... c) arrives.
			if len(ev.Raw) >= 4 && ev.Raw[0] == 0x1b && ev.Raw[1] == '[' && ev.Raw[2] == '?' && ev.Raw[len(ev.Raw)-1] == 'c' {
				_ = a.sess.SetInputExpect(0)
			}
		}
		return false

	case opentui.InputPaste:
		if ed := a.activeEditor(); ed != nil && ev.Text != "" {
			ed.InsertPaste(ev.Text)
			return true
		}
		return false

	case opentui.InputMouse:
		return a.handleMouse(ev)

	case opentui.InputKey:
		return a.handleKey(ev)
	}
	return false
}

func (a *App) handleKey(ev opentui.InputEvent) bool {
	keyStr, keyMsg, ok := translateKey(ev)
	if !ok {
		return false
	}

	// Global help overlay
	if a.showHelp {
		if keyStr == "esc" || keyStr == "f1" || keyStr == "q" || keyStr == "enter" {
			a.showHelp = false
			return true
		}
		return false
	}

	if keyStr == "f1" {
		a.showHelp = !a.showHelp
		return true
	}

	// Toggle file explorer sidebar
	if keyStr == "ctrl+b" {
		a.showExplorer = !a.showExplorer
		a.explorerHas = a.showExplorer
		if a.showExplorer {
			a.explorer.Refresh()
		}
		return true
	}

	// When focus is inside the explorer sidebar
	if a.showExplorer && a.explorerHas {
		switch keyStr {
		case "esc":
			a.explorerHas = false
			return true
		case "up":
			a.explorer.Move(-1, a.height-4)
			return true
		case "down":
			a.explorer.Move(1, a.height-4)
			return true
		case "enter":
			if path := a.explorer.Activate(); path != "" {
				a.openInTab(path)
				a.explorerHas = false
			}
			return true
		case "r":
			a.explorer.Refresh()
			return true
		}
	}

	ed := a.activeEditor()
	if ed == nil {
		return false
	}
	mode := ed.CurrentMode()

	// App-level tab / split / quit shortcuts when not inside modal text inputs
	if mode == editor.ModeNormal || mode == editor.ModeWelcome {
		switch keyStr {
		case "ctrl+t":
			a.newTab()
			return true
		case "ctrl+w":
			a.closeActiveTab()
			return true
		case "f7":
			p := a.activePane()
			if len(p.Tabs) > 1 {
				p.Active = (p.Active - 1 + len(p.Tabs)) % len(p.Tabs)
				return true
			}
		case "f8":
			p := a.activePane()
			if len(p.Tabs) > 1 {
				p.Active = (p.Active + 1) % len(p.Tabs)
				return true
			}
		case "ctrl+\\":
			if a.right == nil {
				m := editor.New()
				a.wireEditor(m, ed.Config().Theme, false)
				a.right = newPane(m)
				a.activeSide = 1
				a.setNotice("Split pane opened (Ctrl+\\ to switch)")
			} else {
				a.activeSide = 1 - a.activeSide
			}
			return true
		case "ctrl+q":
			if a.hasAnyModified() && len(a.activePane().Tabs) == 1 && ed.Modified() {
				// Delegate to editor's built-in confirm dialog
				_, cmd := ed.Update(keyMsg)
				if cmd != nil {
					a.shouldQuit = true
				}
				return true
			}
			if a.hasAnyModified() {
				_, _ = ed.Update(keyMsg)
				return true
			}
			a.shouldQuit = true
			return true
		case "ctrl+shift+d":
			ed.DuplicateLine()
			return true
		case "ctrl+shift+k":
			ed.DeleteLine()
			return true
		case "shift+alt+f":
			ed.ExecuteAction("format.document")
			return true
		}

		// Ctrl+1..9 jump to tab N
		if len(keyStr) == 6 && strings.HasPrefix(keyStr, "ctrl+") && keyStr[5] >= '1' && keyStr[5] <= '9' {
			idx := int(keyStr[5] - '1')
			p := a.activePane()
			if idx < len(p.Tabs) {
				p.Active = idx
				return true
			}
		}
	}

	// Replace All shortcut inside Replace mode
	if mode == editor.ModeReplace && keyStr == "alt+a" {
		ed.ReplaceAll()
		return true
	}

	// Delegate to editor.Model
	_, cmd := ed.Update(keyMsg)
	if tab := a.activePane().current(); tab != nil {
		tab.Name = tabDisplayName(tab.Editor)
		if tab.Editor.CloseRequested() {
			a.forceCloseActiveTab()
		}
	}

	// Sync explorer visibility if toggled via command palette
	if ed.Config().ShowExplorer != a.showExplorer && keyStr == "enter" {
		a.showExplorer = ed.Config().ShowExplorer
		if a.showExplorer {
			a.explorer.Refresh()
		}
	}

	if cmd != nil && ed.CurrentMode() != editor.ModeConfirm {
		// tea.Quit returned by editor (e.g. Discard on confirm dialog)
		if len(a.activePane().Tabs) <= 1 && a.right == nil {
			a.shouldQuit = true
		}
	}
	return true
}

func (a *App) handleMouse(ev opentui.InputEvent) bool {
	// Mouse wheel scrolling
	if ev.Action == opentui.InputMouseScroll {
		ed := a.activeEditor()
		if ed == nil {
			return false
		}
		switch ev.Code {
		case 0: // up
			ed.ScrollBy(-3)
		case 1: // down
			ed.ScrollBy(3)
		}
		return true
	}

	if ev.Action != opentui.InputMouseDown {
		return false
	}

	hit, err := a.sess.HitTest(int32(ev.X), int32(ev.Y))
	if err != nil {
		return false
	}

	switch {
	case hit == hitTabNew:
		a.newTab()
		return true
	case hit >= hitTabBase && hit < hitTabNew:
		idx := int(hit - hitTabBase)
		p := a.activePane()
		if idx >= 0 && idx < len(p.Tabs) {
			p.Active = idx
			a.explorerHas = false
			return true
		}
	case hit >= hitExplorerBase && hit < hitPaneLeft:
		idx := int(hit - hitExplorerBase)
		actual := a.explorer.Scroll + idx
		if actual >= 0 && actual < len(a.explorer.Items) {
			a.explorer.Selected = actual
			if path := a.explorer.Activate(); path != "" {
				a.openInTab(path)
				a.explorerHas = false
			}
			return true
		}
	case hit == hitPaneLeft:
		a.activeSide = 0
		a.explorerHas = false
	case hit == hitPaneRight && a.right != nil:
		a.activeSide = 1
		a.explorerHas = false
	}

	// Map click to editor cursor position (accounting for tab bar, explorer, gutter).
	ed := a.activeEditor()
	if ed == nil || (ed.CurrentMode() != editor.ModeNormal && ed.CurrentMode() != editor.ModeWelcome) {
		return false
	}
	contentY := int(ev.Y) - 1 // below tab bar
	if ed.CurrentMode() == editor.ModeSearch || ed.CurrentMode() == editor.ModeReplace || ed.CurrentMode() == editor.ModeRename {
		contentY--
	}
	if contentY < 0 {
		return false
	}

	paneLeftX := 0
	if a.showExplorer {
		paneLeftX = 26
	}
	if a.right != nil && a.activeSide == 1 {
		remain := a.width - paneLeftX
		paneLeftX += remain / 2
	}
	gutterW := 0
	if ed.Config().ShowLineNumbers {
		gutterW = lineNumWidthFor(ed.Buffer().LineCount()) + 2
	}
	if a.right != nil {
		gutterW++ // pane border
	}
	col := int(ev.X) - paneLeftX - gutterW + ed.Viewport().ScrollX()
	if col < 0 {
		col = 0
	}
	line := ed.Viewport().ScrollY() + contentY
	if ed.CurrentMode() == editor.ModeWelcome {
		return false
	}
	ed.SetCursorPos(line, col)
	return true
}

func (a *App) newTab() {
	m := editor.New()
	if cur := a.activeEditor(); cur != nil {
		m.SetTheme(cur.Config().Theme)
	}
	a.wireEditor(m, "", false)
	p := a.activePane()
	p.Tabs = append(p.Tabs, &TabItem{Editor: m, Name: "[new]"})
	p.Active = len(p.Tabs) - 1
}

func (a *App) openInTab(path string) {
	p := a.activePane()
	// Focus existing tab if already open.
	clean := filepath.Clean(path)
	for i, t := range p.Tabs {
		if filepath.Clean(t.Editor.Filename()) == clean {
			p.Active = i
			return
		}
	}
	m, err := editor.NewWithFile(clean)
	if err != nil {
		a.setNotice(fmt.Sprintf("Open error: %v", err))
		return
	}
	if cur := a.activeEditor(); cur != nil {
		m.SetTheme(cur.Config().Theme)
	}
	a.wireEditor(m, "", false)
	// Replace empty welcome tab if it's the only one.
	if len(p.Tabs) == 1 && p.Tabs[0].Editor.Filename() == "" && !p.Tabs[0].Editor.Modified() && p.Tabs[0].Editor.Buffer().Len() == 0 {
		p.Tabs[0] = &TabItem{Editor: m, Name: tabDisplayName(m)}
		p.Active = 0
		return
	}
	p.Tabs = append(p.Tabs, &TabItem{Editor: m, Name: tabDisplayName(m)})
	p.Active = len(p.Tabs) - 1
}

func (a *App) closeActiveTab() {
	p := a.activePane()
	tab := p.current()
	if tab == nil {
		return
	}
	if tab.Editor.Modified() {
		tab.Editor.ConfirmCloseTabMode()
		return
	}
	a.forceCloseActiveTab()
}

func (a *App) forceCloseActiveTab() {
	p := a.activePane()
	if len(p.Tabs) == 0 {
		return
	}
	p.Tabs[p.Active].Editor.SaveRecentFiles()
	p.Tabs = append(p.Tabs[:p.Active], p.Tabs[p.Active+1:]...)
	if len(p.Tabs) == 0 {
		if a.activeSide == 1 && a.right != nil {
			a.right = nil
			a.activeSide = 0
			return
		}
		if a.right != nil {
			a.left = a.right
			a.right = nil
			a.activeSide = 0
			return
		}
		a.shouldQuit = true
		return
	}
	if p.Active >= len(p.Tabs) {
		p.Active = len(p.Tabs) - 1
	}
}

func (a *App) hasAnyModified() bool {
	for _, pane := range []*Pane{a.left, a.right} {
		if pane == nil {
			continue
		}
		for _, t := range pane.Tabs {
			if t.Editor.Modified() {
				return true
			}
		}
	}
	return false
}

// --- OpenTUI Scene Graph Builder ---

func (a *App) renderFrame(force bool) error {
	pal := a.currentPalette()
	bg := opentui.RGB3(pal.BG)

	// Destroy previous root tree cleanly (all children freed by OpenTUI).
	if a.root.IsValid() {
		_ = a.sess.DestroyNode(a.root)
		a.root = opentui.Handle{}
	}

	root, err := a.sess.CreateNode(opentui.SceneRoot, 0)
	if err != nil {
		return err
	}
	a.root = root
	_ = a.sess.SetFlexDirection(root, opentui.FlexDirectionColumn)

	// 1. Tab bar (top row, height 1)
	a.buildTabBar(root, pal)

	// 2. Main workspace row (Explorer + Editor Pane(s))
	workspace, err := a.sess.CreateNode(opentui.SceneBox, 0)
	if err != nil {
		return err
	}
	_ = a.sess.SetFlexDirection(workspace, opentui.FlexDirectionRow)
	_ = a.sess.SetFlexGrow(workspace, 1)
	_ = a.sess.SetWidthPercent(workspace, 100)
	_ = a.sess.MoveNode(workspace, root, 1)

	explorerW := 0
	if a.showExplorer && a.width >= 50 {
		explorerW = 26
		a.buildExplorer(workspace, pal, explorerW, a.height-2)
	}

	remainW := a.width - explorerW
	contentH := a.height - 2
	if contentH < 3 {
		contentH = 3
	}

	if a.right == nil {
		a.buildEditorPane(workspace, a.left, pal, remainW, contentH, false, true, hitPaneLeft, 0)
	} else {
		leftW := remainW / 2
		rightW := remainW - leftW
		a.buildEditorPane(workspace, a.left, pal, leftW, contentH, true, a.activeSide == 0, hitPaneLeft, 0)
		a.buildEditorPane(workspace, a.right, pal, rightW, contentH, true, a.activeSide == 1, hitPaneRight, 1)
	}

	// 3. Status bar (bottom row, height 1)
	a.buildStatusBar(root, pal)

	// 4. Floating modal overlays (Command Palette, File Picker, Save As, Confirm, GoToLine, Help)
	if a.showHelp {
		a.buildHelpOverlay(root, pal)
	} else if ed := a.activeEditor(); ed != nil {
		switch ed.CurrentMode() {
		case editor.ModePalette:
			a.buildPaletteModal(root, ed, pal)
		case editor.ModeFilePicker:
			a.buildFilePickerModal(root, ed, pal)
		case editor.ModeSaveAs:
			a.buildSimpleInputModal(root, pal, " Save As ", "Enter path:", ed.SaveAsQuery(), "Enter to save • Esc to cancel")
		case editor.ModeGoToLine:
			a.buildSimpleInputModal(root, pal, " Go to Line ", "Line number:", ed.GoToLineInput(), "Enter to jump • Esc to cancel")
		case editor.ModeConfirm:
			a.buildConfirmModal(root, ed, pal)
		}
	}

	_, err = a.sess.PaintAndCommit(bg, true, force)
	if err != nil {
		return err
	}

	// Sync hardware terminal cursor to active editor cursor
	a.syncHardwareCursor(explorerW, pal)
	return nil
}

func (a *App) buildTabBar(parent opentui.Handle, pal highlight.ThemePalette) {
	bar, err := a.sess.CreateNode(opentui.SceneBox, 0)
	if err != nil {
		return
	}
	_ = a.sess.SetFlexDirection(bar, opentui.FlexDirectionRow)
	_ = a.sess.SetJustifyContent(bar, opentui.JustifySpaceBetween)
	_ = a.sess.SetHeight(bar, 1)
	_ = a.sess.SetWidthPercent(bar, 100)
	_ = a.sess.SetPaint(bar, opentui.PaintOptions{
		Opacity:    1,
		ShouldFill: 1,
		Background: opentui.RGB3(pal.Surface),
	})
	_ = a.sess.MoveNode(bar, parent, 0)

	leftRow, _ := a.sess.CreateNode(opentui.SceneBox, 0)
	_ = a.sess.SetFlexDirection(leftRow, opentui.FlexDirectionRow)
	_ = a.sess.SetHeight(leftRow, 1)
	_ = a.sess.MoveNode(leftRow, bar, 0)

	pane := a.activePane()
	for i, tab := range pane.Tabs {
		if i >= 12 {
			break
		}
		isActive := i == pane.Active
		tBG := pal.TabInactiveBG
		tFG := pal.TabInactiveFG
		var attr uint32
		if isActive {
			tBG = pal.TabActiveBG
			tFG = pal.TabActiveFG
			attr = opentui.AttrBold
		}
		name := tab.Name
		if utf8.RuneCountInString(name) > 22 {
			r := []rune(name)
			name = string(r[:19]) + "..."
		}
		chunks := []opentui.StyledChunk{{Text: " ", BG: opentui.RGB3(tBG), HasBG: true}}
		if tab.Editor.Modified() {
			chunks = append(chunks, opentui.StyledChunk{Text: "● ", FG: opentui.RGB3(pal.Warning), HasFG: true, BG: opentui.RGB3(tBG), HasBG: true})
		}
		chunks = append(chunks, opentui.StyledChunk{Text: name + " ", FG: opentui.RGB3(tFG), HasFG: true, BG: opentui.RGB3(tBG), HasBG: true, Attributes: attr})

		tnode, _ := a.sess.CreateNode(opentui.SceneText, hitTabBase+uint32(i))
		_ = a.sess.SetHeight(tnode, 1)
		_ = a.sess.SetStyledText(tnode, chunks)
		_ = a.sess.MoveNode(tnode, leftRow, uint32(i))
	}

	plusNode, _ := a.sess.CreateNode(opentui.SceneText, hitTabNew)
	_ = a.sess.SetHeight(plusNode, 1)
	_ = a.sess.SetStyledText(plusNode, []opentui.StyledChunk{
		{Text: " + ", FG: opentui.RGB3(pal.Accent), HasFG: true, BG: opentui.RGB3(pal.Surface), HasBG: true, Attributes: opentui.AttrBold},
	})
	_ = a.sess.MoveNode(plusNode, leftRow, uint32(len(pane.Tabs)))

	// Right badge showing OpenTUI engine & split status
	badge := "OpenTUI " + opentui.NativeVersion
	if a.right != nil {
		badge = "SPLIT • " + badge
	}
	rnode, _ := a.sess.CreateNode(opentui.SceneText, 0)
	_ = a.sess.SetHeight(rnode, 1)
	_ = a.sess.SetStyledText(rnode, []opentui.StyledChunk{
		{Text: badge + " ", FG: opentui.RGB3(pal.TextMuted), HasFG: true, BG: opentui.RGB3(pal.Surface), HasBG: true},
	})
	_ = a.sess.MoveNode(rnode, bar, 1)
}

func (a *App) buildExplorer(parent opentui.Handle, pal highlight.ThemePalette, width, height int) {
	box, _ := a.sess.CreateNode(opentui.SceneBox, 0)
	_ = a.sess.SetFlexDirection(box, opentui.FlexDirectionColumn)
	_ = a.sess.SetWidth(box, float32(width))
	_ = a.sess.SetHeight(box, float32(height))
	_ = a.sess.SetOverflow(box, opentui.OverflowHidden)

	bColor := pal.Border
	if a.explorerHas {
		bColor = pal.BorderActive
	}
	_ = a.sess.SetPaint(box, opentui.PaintOptions{
		Opacity:     1,
		ShouldFill:  1,
		BorderSides: opentui.BorderRight | opentui.BorderTop,
		BorderStyle: opentui.BorderSingle,
		Background:  opentui.RGB3(pal.Surface),
		BorderColor: opentui.RGB3(bColor),
	})
	title := " " + filepath.Base(a.explorer.Root) + " "
	_ = a.sess.SetBoxTitle(box, title, opentui.AlignLeft, opentui.RGB3(pal.Accent), "", opentui.AlignLeft)
	_ = a.sess.MoveNode(box, parent, 0)

	innerH := height - 1
	if innerH < 1 {
		innerH = 1
	}
	maxW := width - 2
	if maxW < 6 {
		maxW = 6
	}

	for row := 0; row < innerH; row++ {
		idx := a.explorer.Scroll + row
		if idx >= len(a.explorer.Items) {
			break
		}
		item := a.explorer.Items[idx]
		indent := strings.Repeat("  ", item.Depth)
		icon := "· "
		fg := pal.FG
		if item.IsDir {
			if item.Expanded {
				icon = "▾ "
			} else {
				icon = "▸ "
			}
			fg = pal.Accent
		}
		label := indent + icon + item.Name
		if utf8.RuneCountInString(label) > maxW {
			r := []rune(label)
			label = string(r[:maxW-1]) + "…"
		} else {
			label += strings.Repeat(" ", maxW-utf8.RuneCountInString(label))
		}
		bg := pal.Surface
		var attr uint32
		if idx == a.explorer.Selected {
			bg = pal.SelectionBG
			attr = opentui.AttrBold
		}
		ln, _ := a.sess.CreateNode(opentui.SceneText, hitExplorerBase+uint32(row))
		_ = a.sess.SetHeight(ln, 1)
		_ = a.sess.SetStyledText(ln, []opentui.StyledChunk{
			{Text: label, FG: opentui.RGB3(fg), HasFG: true, BG: opentui.RGB3(bg), HasBG: true, Attributes: attr},
		})
		_ = a.sess.MoveNode(ln, box, uint32(row))
	}
}

func (a *App) buildEditorPane(parent opentui.Handle, pane *Pane, pal highlight.ThemePalette, width, height int, isSplit, isFocused bool, hitID uint32, childIdx uint32) {
	tab := pane.current()
	if tab == nil {
		return
	}
	ed := tab.Editor

	box, _ := a.sess.CreateNode(opentui.SceneBox, hitID)
	_ = a.sess.SetFlexDirection(box, opentui.FlexDirectionColumn)
	_ = a.sess.SetFlexGrow(box, 1)
	_ = a.sess.SetWidth(box, float32(width))
	_ = a.sess.SetHeight(box, float32(height))
	_ = a.sess.SetOverflow(box, opentui.OverflowHidden)

	var borderSides uint32
	if isSplit {
		borderSides = opentui.BorderLeft
	}
	bColor := pal.Border
	if isSplit && isFocused {
		bColor = pal.BorderActive
	}
	_ = a.sess.SetPaint(box, opentui.PaintOptions{
		Opacity:     1,
		ShouldFill:  1,
		BorderSides: borderSides,
		BorderStyle: opentui.BorderSingle,
		Background:  opentui.RGB3(pal.BG),
		BorderColor: opentui.RGB3(bColor),
	})
	_ = a.sess.MoveNode(box, parent, childIdx)

	innerW := width
	if isSplit {
		innerW--
	}
	if innerW < 10 {
		innerW = 10
	}

	// Keep editor viewport synchronized with OpenTUI pane geometry.
	barRows := 0
	if ed.CurrentMode() == editor.ModeSearch || ed.CurrentMode() == editor.ModeReplace || ed.CurrentMode() == editor.ModeRename {
		barRows = 1
	}
	ed.Resize(innerW, height-barRows+1)

	rowIdx := uint32(0)

	// Welcome screen (clean centered layout inside the OpenTUI pane)
	if ed.CurrentMode() == editor.ModeWelcome {
		a.buildWelcomeContent(box, ed, pal, innerW, height)
		return
	}

	// Optional inline Search / Replace / Rename bar
	if ed.CurrentMode() == editor.ModeSearch || ed.CurrentMode() == editor.ModeReplace {
		q, rep, matches, cur := ed.SearchStateSnapshot()
		text := fmt.Sprintf(" Find: %s", q)
		if ed.CurrentMode() == editor.ModeReplace {
			text += fmt.Sprintf("   Replace: %s  [Alt+A: All]", rep)
		}
		if len(matches) > 0 {
			text += fmt.Sprintf("   [%d/%d]", cur+1, len(matches))
		} else if q != "" {
			text += "   [no matches]"
		}
		sbar, _ := a.sess.CreateNode(opentui.SceneText, 0)
		_ = a.sess.SetHeight(sbar, 1)
		_ = a.sess.SetStyledText(sbar, []opentui.StyledChunk{
			{Text: padTo(text, innerW), FG: opentui.RGB3(pal.FG), HasFG: true, BG: opentui.RGB3(pal.Overlay), HasBG: true},
		})
		_ = a.sess.MoveNode(sbar, box, rowIdx)
		rowIdx++
	} else if ed.CurrentMode() == editor.ModeRename {
		in, rerr := ed.RenameStateSnapshot()
		text := fmt.Sprintf(" Rename: %s → %s", tabDisplayName(ed), in)
		if rerr != "" {
			text += "  (" + rerr + ")"
		}
		rbar, _ := a.sess.CreateNode(opentui.SceneText, 0)
		_ = a.sess.SetHeight(rbar, 1)
		_ = a.sess.SetStyledText(rbar, []opentui.StyledChunk{
			{Text: padTo(text, innerW), FG: opentui.RGB3(pal.FG), HasFG: true, BG: opentui.RGB3(pal.Overlay), HasBG: true},
		})
		_ = a.sess.MoveNode(rbar, box, rowIdx)
		rowIdx++
	}

	// Editor code lines rendered directly with OpenTUI native truecolor StyledChunks!
	lines := ed.Buffer().Lines()
	cfg := ed.Config()
	lineNumW := lineNumWidthFor(len(lines))
	gutterW := 0
	if cfg.ShowLineNumbers {
		gutterW = lineNumW + 2
	}
	textW := innerW - gutterW
	if textW < 5 {
		textW = 5
	}
	codeH := height - barRows
	scrollY := ed.Viewport().ScrollY()
	scrollX := ed.Viewport().ScrollX()

	for i := 0; i < codeH; i++ {
		lineIdx := scrollY + i
		if lineIdx >= len(lines) {
			tilde, _ := a.sess.CreateNode(opentui.SceneText, 0)
			_ = a.sess.SetHeight(tilde, 1)
			_ = a.sess.SetStyledText(tilde, []opentui.StyledChunk{
				{Text: "~", FG: opentui.RGB3(pal.TextMuted), HasFG: true, BG: opentui.RGB3(pal.BG), HasBG: true},
			})
			_ = a.sess.MoveNode(tilde, box, rowIdx)
			rowIdx++
			continue
		}
		chunks := buildEditorLineChunks(
			ed, pal, lineIdx, lines[lineIdx],
			lineNumW, cfg.ShowLineNumbers, cfg.RelativeLineNumbers,
			cfg.ShowIndentGuides, cfg.HighlightCurrentLine,
			scrollX, textW,
		)
		lnode, _ := a.sess.CreateNode(opentui.SceneText, 0)
		_ = a.sess.SetHeight(lnode, 1)
		_ = a.sess.SetTextOptions(lnode, opentui.TextOptions{
			Foreground: opentui.RGB3(pal.FG),
			Background: opentui.RGB3(pal.BG),
			Truncate:   1,
		})
		_ = a.sess.SetStyledText(lnode, chunks)
		_ = a.sess.MoveNode(lnode, box, rowIdx)
		rowIdx++
	}
}

func (a *App) buildWelcomeContent(parent opentui.Handle, ed *editor.Model, pal highlight.ThemePalette, width, height int) {
	wrap, _ := a.sess.CreateNode(opentui.SceneBox, 0)
	_ = a.sess.SetFlexDirection(wrap, opentui.FlexDirectionColumn)
	_ = a.sess.SetJustifyContent(wrap, opentui.JustifyCenter)
	_ = a.sess.SetAlignItems(wrap, opentui.AlignFlexCenter)
	_ = a.sess.SetWidth(wrap, float32(width))
	_ = a.sess.SetHeight(wrap, float32(height))
	_ = a.sess.MoveNode(wrap, parent, 0)

	card, _ := a.sess.CreateNode(opentui.SceneBox, 0)
	_ = a.sess.SetFlexDirection(card, opentui.FlexDirectionColumn)
	cardW := min(54, width-4)
	if cardW < 24 {
		cardW = 24
	}
	_ = a.sess.SetWidth(card, float32(cardW))
	_ = a.sess.SetPadding(card, opentui.EdgeAll, 1)
	_ = a.sess.SetPaint(card, opentui.PaintOptions{
		Opacity:     1,
		ShouldFill:  1,
		BorderSides: opentui.BorderAll,
		BorderStyle: opentui.BorderRounded,
		Background:  opentui.RGB3(pal.Overlay),
		BorderColor: opentui.RGB3(pal.BorderActive),
	})
	_ = a.sess.SetBoxTitle(card, " cmdit "+editor.Version+" ", opentui.AlignCenter, opentui.RGB3(pal.Accent), " OpenTUI "+opentui.NativeVersion+" ", opentui.AlignRight)
	_ = a.sess.MoveNode(card, wrap, 0)

	addLine := func(idx uint32, chunks []opentui.StyledChunk) {
		n, _ := a.sess.CreateNode(opentui.SceneText, 0)
		_ = a.sess.SetHeight(n, 1)
		_ = a.sess.SetStyledText(n, chunks)
		_ = a.sess.MoveNode(n, card, idx)
	}

	idx := uint32(0)
	addLine(idx, []opentui.StyledChunk{
		{Text: "Text editor for humans — Linux & Windows", FG: opentui.RGB3(pal.FG), HasFG: true, Attributes: opentui.AttrBold},
	})
	idx++
	addLine(idx, []opentui.StyledChunk{
		{Text: "Powered by OpenTUI native flexbox engine", FG: opentui.RGB3(pal.TextMuted), HasFG: true, Attributes: opentui.AttrItalic},
	})
	idx++
	addLine(idx, []opentui.StyledChunk{{Text: " "}})
	idx++

	shortcuts := [][2]string{
		{"Ctrl+O", "Open file picker"},
		{"Ctrl+B", "Toggle file explorer"},
		{"Ctrl+P", "Command palette"},
		{"Ctrl+\\", "Split editor pane"},
		{"F1", "Keyboard shortcuts"},
		{"F6", "Cycle 7 truecolor themes"},
		{"Ctrl+Q", "Quit"},
	}
	for _, sc := range shortcuts {
		addLine(idx, []opentui.StyledChunk{
			{Text: fmt.Sprintf("  %-8s ", sc[0]), FG: opentui.RGB3(pal.Accent), HasFG: true, Attributes: opentui.AttrBold},
			{Text: sc[1], FG: opentui.RGB3(pal.FG), HasFG: true},
		})
		idx++
	}

	if recent := ed.RecentFiles(); len(recent) > 0 {
		addLine(idx, []opentui.StyledChunk{{Text: " "}})
		idx++
		addLine(idx, []opentui.StyledChunk{
			{Text: "Recent files:", FG: opentui.RGB3(pal.TextMuted), HasFG: true, Attributes: opentui.AttrBold},
		})
		idx++
		for i, f := range recent {
			if i >= 4 {
				break
			}
			label := f
			if utf8.RuneCountInString(label) > cardW-8 {
				r := []rune(label)
				label = "…" + string(r[len(r)-(cardW-9):])
			}
			addLine(idx, []opentui.StyledChunk{
				{Text: fmt.Sprintf("  %d. %s", i+1, label), FG: opentui.RGB3(pal.FG), HasFG: true},
			})
			idx++
		}
	}

	addLine(idx, []opentui.StyledChunk{{Text: " "}})
	idx++
	addLine(idx, []opentui.StyledChunk{
		{Text: "Start typing to create a new file...", FG: opentui.RGB3(pal.Success), HasFG: true},
	})
}

func (a *App) buildStatusBar(parent opentui.Handle, pal highlight.ThemePalette) {
	bar, _ := a.sess.CreateNode(opentui.SceneBox, 0)
	_ = a.sess.SetFlexDirection(bar, opentui.FlexDirectionRow)
	_ = a.sess.SetJustifyContent(bar, opentui.JustifySpaceBetween)
	_ = a.sess.SetHeight(bar, 1)
	_ = a.sess.SetWidthPercent(bar, 100)
	_ = a.sess.SetPaint(bar, opentui.PaintOptions{
		Opacity:    1,
		ShouldFill: 1,
		Background: opentui.RGB3(pal.StatusBG),
	})
	_ = a.sess.MoveNode(bar, parent, 2)

	ed := a.activeEditor()
	if ed == nil {
		return
	}
	line, col := ed.CursorPos()
	lang := ed.Language()
	if lang == "" {
		lang = "text"
	}
	left := []opentui.StyledChunk{}
	sbg := opentui.RGB3(pal.StatusBG)
	sfg := opentui.RGB3(pal.StatusFG)

	// Vim mode badge
	if vm := ed.VimModeName(); vm != "" {
		left = append(left, opentui.StyledChunk{
			Text: " " + vm + " ", FG: opentui.RGB3(pal.AccentFG), HasFG: true, BG: opentui.RGB3(pal.Accent), HasBG: true, Attributes: opentui.AttrBold,
		})
	}
	left = append(left, opentui.StyledChunk{
		Text: " " + tabDisplayName(ed), FG: sfg, HasFG: true, BG: sbg, HasBG: true, Attributes: opentui.AttrBold,
	})
	if ed.Modified() {
		left = append(left, opentui.StyledChunk{Text: " ●", FG: opentui.RGB3(pal.Warning), HasFG: true, BG: sbg, HasBG: true})
	}
	if ed.ReadOnly() {
		left = append(left, opentui.StyledChunk{Text: " [RO]", FG: opentui.RGB3(pal.Error), HasFG: true, BG: sbg, HasBG: true})
	}
	if ed.IsBinary() {
		left = append(left, opentui.StyledChunk{Text: " [BIN]", FG: opentui.RGB3(pal.Warning), HasFG: true, BG: sbg, HasBG: true})
	}

	indentBadge := fmt.Sprintf("Spc:%d", ed.Config().TabWidth)
	if !ed.Config().UseSpaces {
		indentBadge = "Tab"
	}
	meta := fmt.Sprintf("  L:%d C:%d  %s  UTF-8  %s  %s", line+1, col+1, lang, ed.LineEnding(), indentBadge)
	if _, _, active := ed.Selection(); active {
		meta += fmt.Sprintf("  (%d sel)", ed.Stats().Selection)
	}
	if len(ed.ExtraCursors()) > 0 {
		meta += fmt.Sprintf("  [%d cursors]", len(ed.ExtraCursors())+1)
	}
	left = append(left, opentui.StyledChunk{Text: meta, FG: sfg, HasFG: true, BG: sbg, HasBG: true})

	if ec, wc := ed.DiagnosticCounts(); ec > 0 || wc > 0 {
		if ec > 0 {
			left = append(left, opentui.StyledChunk{Text: fmt.Sprintf("  E:%d", ec), FG: opentui.RGB3(pal.Error), HasFG: true, BG: sbg, HasBG: true, Attributes: opentui.AttrBold})
		}
		if wc > 0 {
			left = append(left, opentui.StyledChunk{Text: fmt.Sprintf("  W:%d", wc), FG: opentui.RGB3(pal.Warning), HasFG: true, BG: sbg, HasBG: true})
		}
	}

	if ed.Config().AutoSaveEnabled {
		left = append(left, opentui.StyledChunk{Text: "  [AS]", FG: opentui.RGB3(pal.Success), HasFG: true, BG: sbg, HasBG: true})
	}
	if ed.Config().WordWrap {
		left = append(left, opentui.StyledChunk{Text: "  [Wrap]", FG: opentui.RGB3(pal.TextMuted), HasFG: true, BG: sbg, HasBG: true})
	}

	leftNode, _ := a.sess.CreateNode(opentui.SceneText, 0)
	_ = a.sess.SetHeight(leftNode, 1)
	_ = a.sess.SetStyledText(leftNode, left)
	_ = a.sess.MoveNode(leftNode, bar, 0)

	// Right side: transient notice/error or theme + quick hints
	var right []opentui.StyledChunk
	msg := ed.ErrorMessage()
	if a.notice != "" {
		msg = a.notice
	}
	if msg != "" {
		right = append(right, opentui.StyledChunk{
			Text: " " + msg + " ", FG: opentui.RGB3(pal.AccentFG), HasFG: true, BG: opentui.RGB3(pal.Accent), HasBG: true, Attributes: opentui.AttrBold,
		})
	} else {
		right = append(right, opentui.StyledChunk{
			Text: fmt.Sprintf("[%s]  F1 Help  ^P Cmd  ^S Save  ^Q Quit ", ed.Config().Theme),
			FG:   opentui.RGB3(pal.TextMuted), HasFG: true, BG: sbg, HasBG: true,
		})
	}
	rightNode, _ := a.sess.CreateNode(opentui.SceneText, 0)
	_ = a.sess.SetHeight(rightNode, 1)
	_ = a.sess.SetStyledText(rightNode, right)
	_ = a.sess.MoveNode(rightNode, bar, 1)
}

func (a *App) buildModalFrame(parent opentui.Handle, pal highlight.ThemePalette, title string, w, h int) opentui.Handle {
	backdrop, _ := a.sess.CreateNode(opentui.SceneBox, 0)
	_ = a.sess.SetPositionType(backdrop, opentui.PositionAbsolute)
	_ = a.sess.SetPosition(backdrop, opentui.EdgeLeft, 0)
	_ = a.sess.SetPosition(backdrop, opentui.EdgeTop, 0)
	_ = a.sess.SetWidth(backdrop, float32(a.width))
	_ = a.sess.SetHeight(backdrop, float32(a.height))
	_ = a.sess.SetJustifyContent(backdrop, opentui.JustifyCenter)
	_ = a.sess.SetAlignItems(backdrop, opentui.AlignFlexCenter)
	_ = a.sess.MoveNode(backdrop, parent, 3)

	if w > a.width-4 {
		w = a.width - 4
	}
	if h > a.height-4 {
		h = a.height - 4
	}
	box, _ := a.sess.CreateNode(opentui.SceneBox, 0)
	_ = a.sess.SetFlexDirection(box, opentui.FlexDirectionColumn)
	_ = a.sess.SetWidth(box, float32(w))
	_ = a.sess.SetHeight(box, float32(h))
	_ = a.sess.SetPadding(box, opentui.EdgeHorizontal, 1)
	_ = a.sess.SetPaint(box, opentui.PaintOptions{
		ZIndex:      20,
		Opacity:     1,
		ShouldFill:  1,
		BorderSides: opentui.BorderAll,
		BorderStyle: opentui.BorderRounded,
		Background:  opentui.RGB3(pal.Overlay),
		BorderColor: opentui.RGB3(pal.BorderActive),
	})
	_ = a.sess.SetBoxTitle(box, title, opentui.AlignLeft, opentui.RGB3(pal.Accent), "", opentui.AlignLeft)
	_ = a.sess.MoveNode(box, backdrop, 0)
	return box
}

func (a *App) buildPaletteModal(parent opentui.Handle, ed *editor.Model, pal highlight.ThemePalette) {
	query, results, sel := ed.PaletteStateSnapshot()
	w := min(62, a.width-4)
	maxItems := 10
	h := maxItems + 4
	box := a.buildModalFrame(parent, pal, " Command Palette ", w, h)

	add := func(i uint32, chunks []opentui.StyledChunk) {
		n, _ := a.sess.CreateNode(opentui.SceneText, 0)
		_ = a.sess.SetHeight(n, 1)
		_ = a.sess.SetStyledText(n, chunks)
		_ = a.sess.MoveNode(n, box, i)
	}
	add(0, []opentui.StyledChunk{
		{Text: "> ", FG: opentui.RGB3(pal.Accent), HasFG: true, Attributes: opentui.AttrBold},
		{Text: query, FG: opentui.RGB3(pal.FG), HasFG: true},
	})
	add(1, []opentui.StyledChunk{
		{Text: strings.Repeat("─", max(1, w-4)), FG: opentui.RGB3(pal.Border), HasFG: true},
	})

	start := sel - maxItems/2
	if start < 0 {
		start = 0
	}
	end := min(start+maxItems, len(results))
	row := uint32(2)
	for i := start; i < end; i++ {
		act := results[i]
		bg := pal.Overlay
		fg := pal.FG
		scFG := pal.TextMuted
		if i == sel {
			bg = pal.Accent
			fg = pal.AccentFG
			scFG = pal.AccentFG
		}
		labelW := max(10, w-20)
		add(row, []opentui.StyledChunk{
			{Text: fmt.Sprintf(" %-*s", labelW, act.Label), FG: opentui.RGB3(fg), HasFG: true, BG: opentui.RGB3(bg), HasBG: true},
			{Text: fmt.Sprintf("%12s ", act.Shortcut), FG: opentui.RGB3(scFG), HasFG: true, BG: opentui.RGB3(bg), HasBG: true},
		})
		row++
	}
	if len(results) == 0 {
		add(row, []opentui.StyledChunk{
			{Text: " No matching commands", FG: opentui.RGB3(pal.TextMuted), HasFG: true, Attributes: opentui.AttrItalic},
		})
	}
}

func (a *App) buildFilePickerModal(parent opentui.Handle, ed *editor.Model, pal highlight.ThemePalette) {
	dir, query, files, sel := ed.FilePickerSnapshot()
	w := min(68, a.width-4)
	maxItems := 14
	h := maxItems + 4
	box := a.buildModalFrame(parent, pal, " Open File ", w, h)

	add := func(i uint32, chunks []opentui.StyledChunk) {
		n, _ := a.sess.CreateNode(opentui.SceneText, 0)
		_ = a.sess.SetHeight(n, 1)
		_ = a.sess.SetStyledText(n, chunks)
		_ = a.sess.MoveNode(n, box, i)
	}
	add(0, []opentui.StyledChunk{
		{Text: dir + " > ", FG: opentui.RGB3(pal.TextMuted), HasFG: true},
		{Text: query, FG: opentui.RGB3(pal.FG), HasFG: true, Attributes: opentui.AttrBold},
	})
	add(1, []opentui.StyledChunk{
		{Text: strings.Repeat("─", max(1, w-4)), FG: opentui.RGB3(pal.Border), HasFG: true},
	})

	start := sel - maxItems/2
	if start < 0 {
		start = 0
	}
	end := min(start+maxItems, len(files))
	row := uint32(2)
	for i := start; i < end; i++ {
		bg := pal.Overlay
		fg := pal.FG
		if i == sel {
			bg = pal.Accent
			fg = pal.AccentFG
		}
		add(row, []opentui.StyledChunk{
			{Text: padTo(" "+files[i], w-4), FG: opentui.RGB3(fg), HasFG: true, BG: opentui.RGB3(bg), HasBG: true},
		})
		row++
	}
	if len(files) == 0 {
		add(row, []opentui.StyledChunk{
			{Text: " (empty directory)", FG: opentui.RGB3(pal.TextMuted), HasFG: true},
		})
	}
}

func (a *App) buildSimpleInputModal(parent opentui.Handle, pal highlight.ThemePalette, title, label, value, hint string) {
	w := min(56, a.width-4)
	box := a.buildModalFrame(parent, pal, title, w, 6)
	lines := [][]opentui.StyledChunk{
		{{Text: label, FG: opentui.RGB3(pal.TextMuted), HasFG: true}},
		{{Text: "> ", FG: opentui.RGB3(pal.Accent), HasFG: true, Attributes: opentui.AttrBold}, {Text: value, FG: opentui.RGB3(pal.FG), HasFG: true}},
		{{Text: " "}},
		{{Text: hint, FG: opentui.RGB3(pal.TextMuted), HasFG: true}},
	}
	for i, ch := range lines {
		n, _ := a.sess.CreateNode(opentui.SceneText, 0)
		_ = a.sess.SetHeight(n, 1)
		_ = a.sess.SetStyledText(n, ch)
		_ = a.sess.MoveNode(n, box, uint32(i))
	}
}

func (a *App) buildConfirmModal(parent opentui.Handle, ed *editor.Model, pal highlight.ThemePalette) {
	msg := "File modified! Save before quitting?"
	if ed.ConfirmActionKind() == editor.ConfirmCloseTab {
		msg = "File modified! Save before closing tab?"
	}
	box := a.buildModalFrame(parent, pal, " Unsaved Changes ", 48, 6)
	n1, _ := a.sess.CreateNode(opentui.SceneText, 0)
	_ = a.sess.SetHeight(n1, 1)
	_ = a.sess.SetStyledText(n1, []opentui.StyledChunk{{Text: msg, FG: opentui.RGB3(pal.FG), HasFG: true, Attributes: opentui.AttrBold}})
	_ = a.sess.MoveNode(n1, box, 0)

	sp, _ := a.sess.CreateNode(opentui.SceneText, 0)
	_ = a.sess.SetHeight(sp, 1)
	_ = a.sess.SetText(sp, " ")
	_ = a.sess.MoveNode(sp, box, 1)

	n2, _ := a.sess.CreateNode(opentui.SceneText, 0)
	_ = a.sess.SetHeight(n2, 1)
	_ = a.sess.SetStyledText(n2, []opentui.StyledChunk{
		{Text: " [S] Save ", FG: opentui.RGB3(pal.AccentFG), HasFG: true, BG: opentui.RGB3(pal.Success), HasBG: true, Attributes: opentui.AttrBold},
		{Text: "  "},
		{Text: " [D] Discard ", FG: opentui.RGB3(pal.AccentFG), HasFG: true, BG: opentui.RGB3(pal.Error), HasBG: true, Attributes: opentui.AttrBold},
		{Text: "  "},
		{Text: " [C] Cancel ", FG: opentui.RGB3(pal.FG), HasFG: true, BG: opentui.RGB3(pal.Surface), HasBG: true},
	})
	_ = a.sess.MoveNode(n2, box, 2)
}

func (a *App) buildHelpOverlay(parent opentui.Handle, pal highlight.ThemePalette) {
	items := [][2]string{
		{"Ctrl+S / F3", "Save / Save As"},
		{"Ctrl+O / Ctrl+B", "File Picker / Explorer Sidebar"},
		{"Ctrl+P / Ctrl+G", "Command Palette / Go to Line"},
		{"Ctrl+T / Ctrl+W", "New Tab / Close Tab"},
		{"F7 / F8 / Ctrl+1-9", "Prev / Next / Jump Tab"},
		{"Ctrl+\\", "Create / Switch Split Pane"},
		{"Ctrl+F / Ctrl+H / Alt+A", "Find / Replace / Replace All"},
		{"Ctrl+D / Esc", "Multi-cursor / Clear Cursors"},
		{"Ctrl+Shift+D / K", "Duplicate Line / Delete Line"},
		{"Alt+Up / Alt+Down", "Move Line Up / Down"},
		{"Ctrl+/  /  Shift+Alt+F", "Toggle Comment / Format Doc"},
		{"F4 / F5 / F6 / F9", "AutoClose / Vim / Theme / AutoSave"},
		{"F2 / Alt+Z / Ctrl+Q", "Rename / Word Wrap / Quit"},
	}
	w := min(62, a.width-4)
	box := a.buildModalFrame(parent, pal, " Keyboard Shortcuts (Esc to close) ", w, len(items)+3)
	for i, it := range items {
		n, _ := a.sess.CreateNode(opentui.SceneText, 0)
		_ = a.sess.SetHeight(n, 1)
		_ = a.sess.SetStyledText(n, []opentui.StyledChunk{
			{Text: fmt.Sprintf(" %-24s ", it[0]), FG: opentui.RGB3(pal.Accent), HasFG: true, Attributes: opentui.AttrBold},
			{Text: it[1], FG: opentui.RGB3(pal.FG), HasFG: true},
		})
		_ = a.sess.MoveNode(n, box, uint32(i))
	}
}

func (a *App) syncHardwareCursor(explorerW int, pal highlight.ThemePalette) {
	ed := a.activeEditor()
	if ed == nil || a.showHelp || ed.CurrentMode() != editor.ModeNormal || a.explorerHas {
		_ = a.sess.SetCursor(1, 1, false, opentui.CursorStyleLine, false, opentui.RGB3(pal.Accent))
		return
	}
	line, col := ed.CursorPos()
	screenY := 2 + (line - ed.Viewport().ScrollY()) // 1-based + tab bar row
	paneX := explorerW
	if a.right != nil && a.activeSide == 1 {
		paneX += (a.width - explorerW) / 2
	}
	gutterW := 0
	if ed.Config().ShowLineNumbers {
		gutterW = lineNumWidthFor(ed.Buffer().LineCount()) + 2
	}
	if a.right != nil {
		gutterW++
	}
	screenX := 1 + paneX + gutterW + (col - ed.Viewport().ScrollX())
	if screenY < 2 || screenY >= a.height || screenX < 1 || screenX > a.width {
		_ = a.sess.SetCursor(1, 1, false, opentui.CursorStyleLine, false, opentui.RGB3(pal.Accent))
		return
	}
	style := opentui.CursorStyleLine
	if ed.VimModeName() == "NORMAL" || ed.VimModeName() == "VISUAL" {
		style = opentui.CursorStyleBlock
	}
	_ = a.sess.SetCursor(int32(screenX), int32(screenY), true, style, true, opentui.RGB3(pal.Accent))
}

func lineNumWidthFor(count int) int {
	switch {
	case count < 10:
		return 2
	case count < 100:
		return 3
	case count < 1000:
		return 4
	default:
		return 5
	}
}

func padTo(s string, width int) string {
	r := []rune(s)
	if len(r) >= width {
		return string(r[:width])
	}
	return s + strings.Repeat(" ", width-len(r))
}
