package ui

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ExplorerItem represents a single flattened row in the file explorer sidebar.
type ExplorerItem struct {
	Path     string
	Name     string
	Depth    int
	IsDir    bool
	Expanded bool
}

// Explorer manages a collapsible workspace file tree.
type Explorer struct {
	Root     string
	Expanded map[string]bool
	Items    []ExplorerItem
	Selected int
	Scroll   int
}

var ignoredDirs = map[string]bool{
	".git":           true,
	"node_modules":   true,
	".opentui-cache": true,
	".docs_cache":    true,
	"__pycache__":    true,
	".venv":          true,
}

// NewExplorer initializes a file explorer rooted at dir (defaults to cwd).
func NewExplorer(dir string) *Explorer {
	if dir == "" {
		if cwd, err := os.Getwd(); err == nil {
			dir = cwd
		} else {
			dir = "."
		}
	}
	abs, err := filepath.Abs(dir)
	if err == nil {
		dir = abs
	}
	e := &Explorer{
		Root:     dir,
		Expanded: map[string]bool{dir: true},
	}
	e.Refresh()
	return e
}

// Refresh rebuilds the flattened tree list.
func (e *Explorer) Refresh() {
	var items []ExplorerItem
	e.walk(e.Root, 0, &items, 0)
	e.Items = items
	if e.Selected >= len(e.Items) {
		e.Selected = len(e.Items) - 1
	}
	if e.Selected < 0 {
		e.Selected = 0
	}
}

func (e *Explorer) walk(dir string, depth int, out *[]ExplorerItem, budget int) {
	if depth > 6 || len(*out) > 400 {
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	sort.Slice(entries, func(i, j int) bool {
		di, dj := entries[i].IsDir(), entries[j].IsDir()
		if di != dj {
			return di
		}
		return strings.ToLower(entries[i].Name()) < strings.ToLower(entries[j].Name())
	})
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() && ignoredDirs[name] {
			continue
		}
		full := filepath.Join(dir, name)
		isDir := entry.IsDir()
		expanded := isDir && e.Expanded[full]
		*out = append(*out, ExplorerItem{
			Path:     full,
			Name:     name,
			Depth:    depth,
			IsDir:    isDir,
			Expanded: expanded,
		})
		if expanded {
			e.walk(full, depth+1, out, budget+1)
		}
		if len(*out) > 400 {
			return
		}
	}
}

// Move moves the selected index by delta and adjusts scroll for height.
func (e *Explorer) Move(delta, height int) {
	if len(e.Items) == 0 {
		return
	}
	e.Selected += delta
	if e.Selected < 0 {
		e.Selected = 0
	}
	if e.Selected >= len(e.Items) {
		e.Selected = len(e.Items) - 1
	}
	if height > 0 {
		if e.Selected < e.Scroll {
			e.Scroll = e.Selected
		}
		if e.Selected >= e.Scroll+height {
			e.Scroll = e.Selected - height + 1
		}
	}
}

// Activate toggles a directory or returns the file path to open.
func (e *Explorer) Activate() (openPath string) {
	if e.Selected < 0 || e.Selected >= len(e.Items) {
		return ""
	}
	item := e.Items[e.Selected]
	if item.IsDir {
		e.Expanded[item.Path] = !e.Expanded[item.Path]
		e.Refresh()
		return ""
	}
	return item.Path
}
