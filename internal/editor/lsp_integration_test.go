package editor

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/alexlivre/cmdit/internal/lsp"
)

func TestLSPCommandFor(t *testing.T) {
	tests := []struct {
		language string
		cmd      string
		langID   string
		ok       bool
	}{
		{"Go", "gopls", "go", true},
		{"Python", "pyright-langserver", "python", true},
		{"Rust", "rust-analyzer", "rust", true},
		{"TypeScript", "typescript-language-server", "typescript", true},
		{"JavaScript", "typescript-language-server", "javascript", true},
		{"Markdown", "", "", false},
	}
	for _, tt := range tests {
		cmd, _, langID, ok := lspCommandFor(tt.language)
		if cmd != tt.cmd || langID != tt.langID || ok != tt.ok {
			t.Errorf("lspCommandFor(%q) = (%q,%q,%v), want (%q,%q,%v)",
				tt.language, cmd, langID, ok, tt.cmd, tt.langID, tt.ok)
		}
	}
}

func TestFileURI(t *testing.T) {
	uri := fileURI(filepath.Join("some", "dir", "main.go"))
	if !strings.HasPrefix(uri, "file:///") {
		t.Fatalf("uri = %q, want file:/// prefix", uri)
	}
	if strings.Contains(uri, "\\") {
		t.Fatalf("uri contains backslashes: %q", uri)
	}
}

func TestNormalizeURI(t *testing.T) {
	got := normalizeURI("file:///C:\\Code\\Main.go")
	if strings.Contains(got, "\\") {
		t.Fatalf("normalizeURI left a backslash: %q", got)
	}
	if runtime.GOOS == "windows" && got != strings.ToLower(got) {
		t.Fatalf("windows URI should be lowercased: %q", got)
	}
}

func TestStartLSPDisabled(t *testing.T) {
	m := newTestModel("package main\n")
	m.filename = "main.go"
	m.language = "Go"
	m.config.LSPEnabled = false
	if cmd := m.StartLSPCmd(); cmd != nil {
		t.Fatal("lsp_enabled=false must not start a process")
	}
}

func TestDiagnosticsFilteredByURI(t *testing.T) {
	m := newTestModel("")
	client := &lsp.Client{}
	m.lspClient = client

	expected := "file:///project/main.go"
	m.applyDiagnostics(client, expected, "file:///project/other.go", []lsp.Diagnostic{{Severity: 1}})
	if len(m.diagnostics) != 0 {
		t.Fatalf("diagnostics from another file were stored: %+v", m.diagnostics)
	}

	m.applyDiagnostics(client, expected, expected, []lsp.Diagnostic{{Severity: 1}})
	if len(m.diagnostics) != 1 {
		t.Fatalf("diagnostics for this file were not stored: %+v", m.diagnostics)
	}
}

func TestSendDidChangeWithoutClient(t *testing.T) {
	m := newTestModel("x")
	m.filename = "main.go"
	m.sendDidChange()
	if m.lspChangePending {
		t.Fatal("no client means no pending didChange")
	}
	if alive, _, _ := m.lspStatus(); alive {
		t.Fatal("lspStatus should be false without a client")
	}
}
