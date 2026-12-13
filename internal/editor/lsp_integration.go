package editor

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/alexlivre/cmdit/internal/lsp"
)

type lspStartedMsg struct {
	client *lsp.Client
	path   string
	uri    string
	err    error
}

type lspFlushMsg struct{}

func lspTickCmd() tea.Cmd {
	return tea.Tick(120*time.Millisecond, func(time.Time) tea.Msg {
		return lspFlushMsg{}
	})
}

// StartLSPCmd starts the language server asynchronously so the first frame is
// never blocked by initialize.
func (m *Model) StartLSPCmd() tea.Cmd {
	if !m.config.LSPEnabled || m.filename == "" {
		return nil
	}
	serverCmd, args, languageID, ok := lspCommandFor(m.language)
	if !ok {
		return nil
	}

	path := m.filename
	text := m.buf.String()
	uri := fileURI(path)
	rootURI := fileURI(filepath.Dir(path))

	return func() tea.Msg {
		if _, err := exec.LookPath(serverCmd); err != nil {
			return lspStartedMsg{}
		}

		client, err := lsp.NewClient(serverCmd, args...)
		if err != nil {
			return lspStartedMsg{err: err}
		}

		client.OnDiagnostics(func(diagURI string, diagnostics []lsp.Diagnostic) {
			m.applyDiagnostics(client, uri, diagURI, diagnostics)
		})
		client.OnExit(func() {
			m.lspDiagnosticsMu.Lock()
			defer m.lspDiagnosticsMu.Unlock()
			if m.lspClient == client {
				m.lspDead = true
				m.diagnostics = nil
			}
		})

		if _, err := client.Initialize(rootURI); err != nil {
			client.Shutdown()
			return lspStartedMsg{err: err}
		}
		if err := client.DidOpen(uri, languageID, text); err != nil {
			client.Shutdown()
			return lspStartedMsg{err: err}
		}
		return lspStartedMsg{client: client, path: path, uri: uri}
	}
}

// applyDiagnostics stores diagnostics only when they belong to this editor's
// client and file URI.
func (m *Model) applyDiagnostics(client *lsp.Client, expectedURI, diagURI string, diagnostics []lsp.Diagnostic) {
	m.lspDiagnosticsMu.Lock()
	defer m.lspDiagnosticsMu.Unlock()
	if m.lspClient != client || m.lspDead {
		return
	}
	if normalizeURI(diagURI) != normalizeURI(expectedURI) {
		return
	}
	m.diagnostics = make(map[int][]lsp.Diagnostic)
	for _, d := range diagnostics {
		line := d.Range.Start.Line
		m.diagnostics[line] = append(m.diagnostics[line], d)
	}
}

func (m *Model) handleLSPStarted(msg lspStartedMsg) {
	if msg.client == nil {
		if msg.err != nil {
			logError(msg.err, "lsp start")
		}
		return
	}
	if msg.path != m.filename {
		_ = msg.client.DidClose(msg.uri)
		_ = msg.client.Shutdown()
		return
	}

	m.lspDiagnosticsMu.Lock()
	m.lspClient = msg.client
	m.lspDead = false
	m.diagnostics = make(map[int][]lsp.Diagnostic)
	m.lspDiagnosticsMu.Unlock()
	m.lspLastSent = m.buf.String()
	m.lspVersion = 0
	m.lspChangePending = false
	m.lspTickScheduled = false
}

// sendDidChange marks the document dirty for the debounced didChange.
func (m *Model) sendDidChange() {
	if m.filename == "" || m.getLSPClient() == nil {
		return
	}
	m.lspChangePending = true
}

func (m *Model) flushLSPChange() {
	if !m.lspChangePending {
		return
	}
	m.lspChangePending = false

	client := m.getLSPClient()
	if client == nil || m.filename == "" {
		return
	}
	text := m.buf.String()
	if text == m.lspLastSent {
		return
	}
	m.lspVersion++
	if err := client.DidChange(fileURI(m.filename), m.lspVersion, text); err != nil {
		logError(err, "lsp didChange")
		return
	}
	m.lspLastSent = text
}

func (m *Model) getLSPClient() *lsp.Client {
	m.lspDiagnosticsMu.Lock()
	defer m.lspDiagnosticsMu.Unlock()
	if m.lspDead {
		return nil
	}
	return m.lspClient
}

// StopLSP closes the language server, if any. Safe to call repeatedly.
func (m *Model) StopLSP() {
	m.lspDiagnosticsMu.Lock()
	client := m.lspClient
	m.lspClient = nil
	m.lspDead = false
	m.diagnostics = nil
	m.lspDiagnosticsMu.Unlock()

	if client != nil {
		if m.filename != "" {
			_ = client.DidClose(fileURI(m.filename))
		}
		_ = client.Shutdown()
	}
	m.lspChangePending = false
	m.lspTickScheduled = false
	m.lspLastSent = ""
}

// Shutdown releases the language server. Idempotent.
func (m *Model) Shutdown() {
	m.StopLSP()
}

// lspStatus returns whether the server is alive and the diagnostic counts.
func (m *Model) lspStatus() (alive bool, errors, warnings int) {
	m.lspDiagnosticsMu.Lock()
	defer m.lspDiagnosticsMu.Unlock()
	if m.lspClient == nil || m.lspDead {
		return false, 0, 0
	}
	for _, diags := range m.diagnostics {
		for _, d := range diags {
			switch d.Severity {
			case 1:
				errors++
			case 2:
				warnings++
			}
		}
	}
	return true, errors, warnings
}

func lspCommandFor(language string) (cmd string, args []string, languageID string, ok bool) {
	switch strings.ToLower(language) {
	case "go":
		return "gopls", nil, "go", true
	case "python":
		return "pyright-langserver", []string{"--stdio"}, "python", true
	case "rust":
		return "rust-analyzer", nil, "rust", true
	case "typescript":
		return "typescript-language-server", []string{"--stdio"}, "typescript", true
	case "javascript":
		return "typescript-language-server", []string{"--stdio"}, "javascript", true
	default:
		return "", nil, "", false
	}
}

// fileURI converts a local path to a file:// URI.
func fileURI(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	slashed := filepath.ToSlash(abs)
	if !strings.HasPrefix(slashed, "/") {
		slashed = "/" + slashed
	}
	return "file://" + slashed
}

// normalizeURI makes URI comparison case-insensitive on Windows and
// slash-insensitive across platforms.
func normalizeURI(uri string) string {
	uri = strings.ReplaceAll(uri, "\\", "/")
	if runtime.GOOS == "windows" {
		uri = strings.ToLower(uri)
	}
	return uri
}
