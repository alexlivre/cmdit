package main

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/alexlivre/cmdit/internal/editor"
	"github.com/alexlivre/cmdit/internal/tabs"
)

// version is injected by the release build with -ldflags "-X main.version=<tag>".
var version = "dev"

func main() {
	defer func() {
		if r := recover(); r != nil {
			editor.LogPanic(r)
			fmt.Fprintln(os.Stderr, "cmdit crashed. Details were written to ~/.cmdit/cmdit.log")
			fmt.Fprintln(os.Stderr, "Please report it at https://github.com/alexlivre/cmdit/issues")
			os.Exit(1)
		}
	}()

	files, exitCode, done := parseArgs(os.Args[1:])
	if done {
		if exitCode != 0 {
			os.Exit(exitCode)
		}
		return
	}

	editor.SetBuildVersion(version)
	m := tabs.NewWithOptions(files)

	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func parseArgs(args []string) (files []string, exitCode int, done bool) {
	for _, arg := range args {
		switch arg {
		case "-h", "--help":
			printUsage(os.Stdout)
			return nil, 0, true
		case "--version":
			fmt.Printf("cmdit %s\n", version)
			return nil, 0, true
		default:
			if strings.HasPrefix(arg, "-") {
				fmt.Fprintf(os.Stderr, "unknown flag: %s\n\n", arg)
				printUsage(os.Stderr)
				return nil, 2, true
			}
			files = append(files, arg)
		}
	}
	return files, 0, false
}

func printUsage(out *os.File) {
	fmt.Fprint(out, `cmdit - text editor for the terminal

Usage:
  cmdit [files...]
  cmdit --version
  cmdit --help

Flags:
  -h, --help     Show this help and exit
      --version  Print the version and exit

Examples:
  cmdit                       Open the welcome screen
  cmdit main.go               Open one file
  cmdit main.go README.md     Open one tab per file

Essential shortcuts:
  Ctrl+S        Save                  Ctrl+Q        Quit
  Ctrl+O        Open file             Ctrl+P        Command palette
  Ctrl+Z/Y      Undo / Redo           Ctrl+C/X/V    Copy / Cut / Paste
  Ctrl+F        Find                  Ctrl+H        Replace
  Ctrl+G        Go to line            Ctrl+T        New tab
  Ctrl+W        Close tab             F7/F8         Previous / next tab
  Ctrl+\        Split / switch pane   F5            Toggle Vim mode
  Alt+Z         Toggle word wrap      F2            Rename file
`)
}
