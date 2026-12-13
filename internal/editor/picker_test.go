package editor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestFilePickerParentEntryAndOrdering(t *testing.T) {
	dir := testTempDir(t)
	if err := os.Mkdir(filepath.Join(dir, "zdir"), 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"b.txt", "a.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	m := New()
	m.mode = ModeNormal
	m.filePickerDir = dir
	m.loadDirectory()

	if len(m.filePickerFiles) == 0 || m.filePickerFiles[0] != "../" {
		t.Fatalf("first picker entry = %v, want ../", m.filePickerFiles)
	}
	indexOf := func(name string) int {
		for i, entry := range m.filePickerFiles {
			if entry == name {
				return i
			}
		}
		return -1
	}
	if indexOf("zdir/") < 0 || indexOf("a.txt") < 0 || indexOf("b.txt") < 0 {
		t.Fatalf("entries missing: %v", m.filePickerFiles)
	}
	if !(indexOf("zdir/") < indexOf("a.txt") && indexOf("a.txt") < indexOf("b.txt")) {
		t.Fatalf("directories must come before files, alphabetically: %v", m.filePickerFiles)
	}

	root := filepath.VolumeName(dir) + string(os.PathSeparator)
	m.filePickerDir = root
	m.loadDirectory()
	for _, entry := range m.filePickerFiles {
		if entry == "../" {
			t.Fatalf("../ must not appear at the volume root %q", root)
		}
	}
}

func TestKeybindingRequiresModifier(t *testing.T) {
	path := filepath.Join(testTempDir(t), "keys.txt")
	m := newTestModel("")
	m.filename = path
	m.config.Keybindings = map[string]string{"s": "file.save"}

	m.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	if got := m.buf.String(); got != "s" {
		t.Fatalf("plain keybinding intercepted typing: buffer = %q", got)
	}
	if _, err := os.Stat(path); err == nil {
		t.Fatal("unsafe keybinding must not save")
	}

	m.config.Keybindings = map[string]string{"alt+s": "file.save"}
	m.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}, Alt: true})
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("alt+s did not save: %v", err)
	}
	if string(data) != "s" {
		t.Fatalf("saved = %q", data)
	}
}

func TestRecentJSONFormatAndLegacyMigration(t *testing.T) {
	home := testTempDir(t)
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".cmdit")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	legacy := "first.txt\nsecond.txt\n"
	if err := os.WriteFile(filepath.Join(dir, "recent.json"), []byte(legacy), 0600); err != nil {
		t.Fatal(err)
	}

	m := New()
	if len(m.recentFiles) != 2 || !strings.HasSuffix(m.recentFiles[0].Path, "first.txt") {
		t.Fatalf("legacy recent not loaded: %+v", m.recentFiles)
	}

	m.addRecentFile("third.txt")
	m.SaveRecentFiles()

	data, err := os.ReadFile(filepath.Join(dir, "recent.json"))
	if err != nil {
		t.Fatal(err)
	}
	var list recentList
	if err := json.Unmarshal(data, &list); err != nil {
		t.Fatalf("recent.json is not valid JSON: %v (%q)", err, data)
	}
	if list.Version != 1 {
		t.Fatalf("version = %d, want 1", list.Version)
	}
	if len(list.Files) != 3 || !strings.HasSuffix(list.Files[0].Path, "third.txt") {
		t.Fatalf("recent files = %+v", list.Files)
	}
	if list.Files[0].OpenedAt.IsZero() {
		t.Fatal("opened_at missing")
	}

	if runtime.GOOS != "windows" {
		info, err := os.Stat(filepath.Join(dir, "recent.json"))
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0600 {
			t.Fatalf("recent.json mode = %o, want 0600", info.Mode().Perm())
		}
	}

	m2 := New()
	if len(m2.recentFiles) == 0 || !strings.HasSuffix(m2.recentFiles[0].Path, "third.txt") {
		t.Fatalf("JSON recent not reloaded: %+v", m2.recentFiles)
	}
}

func TestRecentCapsAtTen(t *testing.T) {
	home := testTempDir(t)
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	m := New()
	for i := 0; i < 15; i++ {
		m.addRecentFile(filepath.Join(home, "file-"+string(rune('a'+i))+".txt"))
	}
	if len(m.recentFiles) != 10 {
		t.Fatalf("recent files = %d, want 10", len(m.recentFiles))
	}
}

func TestRecentInvalidJSONIsIgnored(t *testing.T) {
	home := testTempDir(t)
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	dir := filepath.Join(home, ".cmdit")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "recent.json"), []byte("{not json"), 0600); err != nil {
		t.Fatal(err)
	}

	m := New()
	if len(m.recentFiles) != 0 {
		t.Fatalf("invalid recent.json loaded %d entries", len(m.recentFiles))
	}
}

func TestStateFilePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not expose POSIX permission bits")
	}
	home := testTempDir(t)
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	m := New()
	m.addRecentFile(filepath.Join(home, "a.txt"))
	m.SaveRecentFiles()
	m.config.Theme = "dark"
	SaveConfig(m.config)

	for _, name := range []string{"recent.json", "config.json"} {
		info, err := os.Stat(filepath.Join(home, ".cmdit", name))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got := info.Mode().Perm(); got != 0600 {
			t.Fatalf("%s mode = %o, want 600", name, got)
		}
	}
}
