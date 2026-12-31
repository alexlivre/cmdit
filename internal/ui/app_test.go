package ui

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/alexb/cmdit/internal/editor"
	"github.com/alexb/cmdit/internal/opentui"
)

func TestOpenTUIAppHeadlessViews(t *testing.T) {
	cfgDir := t.TempDir()
	t.Setenv("HOME", cfgDir)
	t.Setenv("USERPROFILE", cfgDir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(cfgDir, "config"))
	t.Setenv("APPDATA", filepath.Join(cfgDir, "appdata"))
	t.Setenv("LOCALAPPDATA", filepath.Join(cfgDir, "localappdata"))

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if _, err := opentui.FindLibrary(); err != nil {
		t.Skipf("OpenTUI native library unavailable: %v", err)
	}

	// 1. Welcome screen
	app, err := NewApp(nil, 0, "tokyo-night", false)
	if err != nil {
		t.Fatalf("NewApp welcome: %v", err)
	}
	defer app.Destroy()

	frame, err := app.RenderHeadless(100, 30)
	if err != nil {
		t.Fatalf("RenderHeadless welcome: %v", err)
	}
	text := string(frame)
	for _, want := range []string{"cmdit " + editor.Version, "OpenTUI", "Text editor for humans", "Ctrl+P"} {
		if !strings.Contains(text, want) {
			t.Errorf("welcome frame missing %q", want)
		}
	}

	// 2. Open a real Go file, toggle explorer, open split, open palette, open help
	dir := t.TempDir()
	goFile := filepath.Join(dir, "hello.go")
	if err := os.WriteFile(goFile, []byte("package main\n\nfunc main() {\n\tprintln(\"hi\")\n}\n"), 0644); err != nil {
		t.Fatal(err)
	}

	app2, err := NewApp([]string{goFile}, 3, "catppuccin-mocha", false)
	if err != nil {
		t.Fatalf("NewApp file: %v", err)
	}
	defer app2.Destroy()
	app2.explorer = NewExplorer(dir)

	if err := app2.sess.AttachRenderer(100, 30, false); err != nil {
		t.Fatalf("AttachRenderer: %v", err)
	}
	app2.width, app2.height = 100, 30

	render := func() string {
		t.Helper()
		if err := app2.renderFrame(true); err != nil {
			t.Fatalf("renderFrame: %v", err)
		}
		var sb strings.Builder
		if err := app2.sess.DrainAll(func(chunk []byte) error {
			sb.Write(chunk)
			return nil
		}); err != nil {
			t.Fatalf("DrainAll: %v", err)
		}
		return sb.String()
	}

	// Editor frame
	out := render()
	for _, want := range []string{"hello.go", "package", "main", "UTF-8", "LF"} {
		if !strings.Contains(out, want) {
			t.Errorf("editor frame missing %q", want)
		}
	}

	// Toggle explorer sidebar (Ctrl+B)
	app2.handleKey(opentui.InputEvent{Kind: opentui.InputKey, Action: opentui.InputKeyPress, Modifiers: opentui.ModCtrl, Code: 'b'})
	if !app2.showExplorer {
		t.Fatal("expected explorer open after Ctrl+B")
	}
	outExp := render()
	if !strings.Contains(outExp, "hello.go") {
		t.Errorf("explorer frame missing file entry")
	}

	// Open split pane (Ctrl+\)
	app2.explorerHas = false
	app2.handleKey(opentui.InputEvent{Kind: opentui.InputKey, Action: opentui.InputKeyPress, Modifiers: opentui.ModCtrl, Code: '\\'})
	if app2.right == nil {
		t.Fatal("expected split pane after Ctrl+\\")
	}
	outSplit := render()
	if !strings.Contains(outSplit, "SPLIT") {
		t.Errorf("split frame missing SPLIT badge")
	}

	// Open Help overlay (F1)
	app2.handleKey(opentui.InputEvent{Kind: opentui.InputKey, Action: opentui.InputKeyPress, Code: opentui.KeyF1})
	if !app2.showHelp {
		t.Fatal("expected help overlay after F1")
	}
	outHelp := render()
	if !strings.Contains(outHelp, "Keyboard Shortcuts") {
		t.Errorf("help overlay missing title")
	}
	app2.handleKey(opentui.InputEvent{Kind: opentui.InputKey, Action: opentui.InputKeyPress, Code: opentui.KeyEscape})

	// Open Command Palette (Ctrl+P)
	app2.handleKey(opentui.InputEvent{Kind: opentui.InputKey, Action: opentui.InputKeyPress, Modifiers: opentui.ModCtrl, Code: 'p'})
	outPal := render()
	if !strings.Contains(outPal, "Command Palette") {
		t.Errorf("palette frame missing title")
	}
}
