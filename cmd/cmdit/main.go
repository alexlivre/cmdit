package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/alexb/cmdit/internal/editor"
	"github.com/alexb/cmdit/internal/opentui"
	"github.com/alexb/cmdit/internal/tabs"
	"github.com/alexb/cmdit/internal/ui"
)

func main() {
	var (
		showVersion  bool
		checkRuntime bool
		themeFlag    string
		engineFlag   string
		lineFlag     int
		readOnly     bool
	)

	flag.BoolVar(&showVersion, "version", false, "Print version information and exit")
	flag.BoolVar(&showVersion, "v", false, "Print version information and exit")
	flag.BoolVar(&checkRuntime, "check-runtime", false, "Verify OpenTUI native engine availability and exit")
	flag.StringVar(&themeFlag, "theme", "", "Override color theme (dark, tokyo-night, catppuccin-mocha, dracula, monokai, solarized-dark, light)")
	flag.StringVar(&engineFlag, "engine", "opentui", "UI engine: opentui (default) or bubbletea (legacy fallback)")
	flag.IntVar(&lineFlag, "line", 0, "Open first file at the given 1-based line number")
	flag.BoolVar(&readOnly, "readonly", false, "Open files in read-only mode")
	flag.BoolVar(&readOnly, "R", false, "Open files in read-only mode")
	flag.Parse()

	if showVersion {
		fmt.Printf("cmdit %s (%s/%s)\n", editor.Version, runtime.GOOS, runtime.GOARCH)
		fmt.Printf("UI engine: OpenTUI %s (ABI v%d)\n", opentui.NativeVersion, opentui.ContextABIVersion)
		fmt.Printf("Config: %s\n", editor.ConfigFilePath())
		return
	}

	if checkRuntime {
		lib, err := opentui.Load()
		if err != nil {
			fmt.Fprintf(os.Stderr, "OpenTUI check FAILED: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("OpenTUI runtime OK: %s (ABI v%d, %s/%s)\n", lib.Path, lib.ABIVersion(), runtime.GOOS, runtime.GOARCH)
		app, err := ui.NewApp(nil, 0, themeFlag, readOnly)
		if err != nil {
			fmt.Fprintf(os.Stderr, "OpenTUI app init FAILED: %v\n", err)
			os.Exit(1)
		}
		defer app.Destroy()
		frame, err := app.RenderHeadless(80, 24)
		if err != nil {
			fmt.Fprintf(os.Stderr, "OpenTUI headless render FAILED: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Headless frame rendered OK (%d bytes ANSI)\n", len(frame))
		return
	}

	// Collect positional files and support +N shorthand (e.g. cmdit +42 main.go).
	var files []string
	for _, arg := range flag.Args() {
		if strings.HasPrefix(arg, "+") && len(arg) > 1 {
			if n, err := strconv.Atoi(arg[1:]); err == nil && n > 0 {
				lineFlag = n
				continue
			}
		}
		files = append(files, arg)
	}

	// Primary engine: OpenTUI native flexbox engine.
	if strings.EqualFold(engineFlag, "opentui") {
		app, err := ui.NewApp(files, lineFlag, themeFlag, readOnly)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error initializing OpenTUI engine: %v\n", err)
			fmt.Fprintf(os.Stderr, "Tip: run scripts/fetch-opentui.sh (Linux) or scripts/fetch-opentui.ps1 (Windows), or pass --engine bubbletea\n")
			os.Exit(1)
		}
		defer app.Destroy()

		if err := app.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// Legacy fallback: Bubble Tea
	var tm *tabs.TabManager
	var err error
	if len(files) > 0 {
		tm, err = tabs.NewWithFile(files[0])
	} else {
		tm = tabs.New()
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening file: %v\n", err)
		os.Exit(1)
	}
	m := tabs.NewSingle(tm)
	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
