# cmdit — Text editor for humans in the terminal

[![Go](https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go)](https://go.dev)
[![Version](https://img.shields.io/badge/version-v0.4.3-blue)](https://github.com/alexlivre/cmdit/releases)
[![License](https://img.shields.io/badge/license-MIT-blue)](LICENSE)
[![Platforms](https://img.shields.io/badge/platforms-Windows%20%7C%20Linux%20%7C%20macOS-lightgrey)]()

**cmdit** is a terminal text editor made for people — not machines.
Open, type, exit. Works like Notepad. **Zero learning curve.**

Designed to run both on your desktop and via SSH on servers.
A single binary, zero dependencies.

---

## Why does it exist?

| Editor | Problem |
|--------|---------|
| **Vim** | Modes, `:wq`, `hjkl`, months-long learning curve |
| **Nano** | Too limited, no mouse, no undo |
| **Emacs** | `Ctrl+X Ctrl+C` to exit |
| **Helix** | Confusing `selection→action` paradigm |
| **Micro** | Abandoned, no native LSP |

**cmdit** solves: powerful like Vim, simple like Nano, modern like Helix.

---

## Princípio central

**Editar texto nunca pode perder trabalho nem surpreender o usuário.** Nenhuma
funcionalidade visual vale mais do que: o arquivo salvo é exatamente o que foi
lido (mais as edições), o cursor nunca dessincroniza do texto, e o que aparece
na tela é o que está no buffer — inclusive com sintaxe, seleção e busca ligadas
ao mesmo tempo. Quando as duas coisas entram em conflito, a integridade do
arquivo e do cursor vence.

---

## ✨ Features

- ✅ **Modeless** — type like in any editor. No Normal/Insert modes.
- ✅ **Mouse** — click to position cursor, drag to select, scroll to navigate.
- ✅ **Familiar shortcuts** — Ctrl+S, Ctrl+Z, Ctrl+C, Ctrl+V. CUA standard.
- ✅ **Unlimited Undo/Redo** — Ctrl+Z / Ctrl+Y.
- ✅ **Command Palette** — Ctrl+P accesses all commands with fuzzy search.
- ✅ **Syntax Highlighting** — Automatic language detection. dark/light/monokai/dracula/solarized themes.
- ✅ **Find and replace** — Ctrl+F / Ctrl+H with highlight of all occurrences.
- ✅ **Integrated file picker** — Ctrl+O to open files browsing directories.
- ✅ **Rename file** — F2 renames the current file with inline input.
- ✅ **Auto-save** — Automatically saves every 30 seconds. `F9` toggles on/off. `[AutoSave]` indicator on the status bar.
- ✅ **Welcome screen** — Shows recent files when opening without a file.
- ✅ **Confirmation dialog** — Warns when quitting with unsaved changes.
- ✅ **Tabs** — Ctrl+T new tab, Ctrl+W close, F8 next, F7 previous, Ctrl+1-9 jump. ● indicator for modified files.
- ✅ **Multiple cursors** — Ctrl+D adds cursor at the next occurrence of the word, Escape clears. Simultaneous editing across all cursors.
- ✅ **Splits** — Ctrl+\ splits the screen horizontally. Click to focus pane, Ctrl+\ toggles focus.
- ✅ **Indent guides** — Subtle vertical lines at indent levels.
- ✅ **LSP client** — Auto-starts gopls for Go. Error and warning diagnostics on the status bar. Extensible to Python, Rust, TypeScript.
- ✅ **Auto-close brackets** — Automatically closes `() [] {} "" '' \`\``. Smart-skip: typing the closing bracket skips the existing character.
- ✅ **Built-in Vim mode** — `F5` activates Vim mode (Normal/Insert/Visual/Command) with `hjkl`, `dd`, `yy`, `p`, `u`, `:w`, `:q`, `:wq`. Built-in, no plugins.
- ✅ **Theme switching** — `F6` cycles through 5 themes in real time: dark, light, monokai, dracula, solarized-dark.
- ✅ **Word wrap** — `Alt+Z` toggles line wrapping in the viewport.
- ✅ **Format on save** — Automatically formats code on save (gofmt, black, rustfmt).
- ✅ **JSON configuration** — `~/.cmdit/config.json` persists preferences across sessions.
- ✅ **Customizable keybindings** — Remap any key via `config.json`.
- ✅ **Single binary** — One file. Copy and run. Zero dependencies.
- ✅ **Cross-platform** — Windows, Linux, macOS. Desktop and SSH server.

### 📋 Planned (v5)

- 🔲 Treesitter for precise syntax highlighting
- 🔲 Rope data structure for large files
- 🔲 Auto-complete popup (LSP)

---

## ⚡ Installation

### One-liner (recommended)

**Windows (PowerShell):**
```powershell
irm https://raw.githubusercontent.com/alexlivre/cmdit/main/install.ps1 | iex
```

**Linux / macOS:**
```bash
curl -sSL https://raw.githubusercontent.com/alexlivre/cmdit/main/install.sh | bash
```

### Pre-compiled

```bash
# Download the binary for your platform at:
# https://github.com/alexlivre/cmdit/releases

# Linux/macOS
chmod +x cmdit
sudo mv cmdit /usr/local/bin/

# Windows
# Move cmdit.exe to a folder in PATH
```

### Go Install

```bash
go install github.com/alexlivre/cmdit/cmd/cmdit@latest
```

### Build from source

```bash
git clone https://github.com/alexlivre/cmdit.git
cd cmdit
go build -o cmdit ./cmd/cmdit
```

---

## 🚀 Usage

```bash
# Open a file
cmdit README.md

# Create new file
cmdit new-file.txt

# Open without file (welcome screen)
cmdit
```

---

## ⌨️ Shortcut guide

### File

| Shortcut | Action |
|---------|--------|
| `Ctrl+S` | Save |
| `Ctrl+O` | Open file |
| `F3` | Save as |
| `F2` | Rename file |
| `F9` | Toggle auto-save |
| `Ctrl+Q` | Quit |

### Tabs and Splits

| Shortcut | Action |
|---------|--------|
| `Ctrl+T` | New tab |
| `Ctrl+W` | Close tab |
| `F8` | Next tab |
| `F7` | Previous tab |
| `Ctrl+1-9` | Go to tab N |
| `Ctrl+\` | Create/toggle split |

### Editing

| Shortcut | Action |
|---------|--------|
| `Ctrl+Z` | Undo |
| `Ctrl+Y` | Redo |
| `Ctrl+C` | Copy (selection or current line) |
| `Ctrl+X` | Cut |
| `Ctrl+V` | Paste |
| `Ctrl+A` | Select all |
| `Backspace` | Delete character to the left |
| `Delete` | Delete character to the right |
| `Tab` | Insert 4 spaces |
| `Ctrl+D` | Add cursor (next occurrence) |
| `Escape` | Clear extra cursors |

### Navigation

| Shortcut | Action |
|---------|--------|
| `↑ ↓ ← →` | Move cursor |
| `Ctrl+← / Ctrl+→` | Jump words |
| `Home / End` | Line start / end |
| `Ctrl+Home / Ctrl+End` | File start / end |
| `PageUp / PageDown` | Scroll page |
| `Mouse click` | Position cursor |
| `Mouse scroll` | Scroll |

### Search

| Shortcut | Action |
|---------|--------|
| `Ctrl+F` | Find |
| `Ctrl+H` | Find and replace |

### Commands

| Shortcut | Action |
|---------|--------|
| `Ctrl+P` | Command palette |
| `Esc` | Close palette / cancel |

---

## 🆚 Competitor comparison

|  | **cmdit** | Vim | Nano | Helix | Micro |
|--|-----------|-----|------|-------|-------|
| Modeless | ✅ | ❌ | ✅ | ⚠️ | ✅ |
| Mouse | ✅ | ❌ | ✅ | ❌ | ✅ |
| Ctrl+C/V/Z | ✅ | ❌ | ❌ | ❌ | ✅ |
| Command Palette | ✅ | ❌ | ❌ | ✅ | ✅ |
| Undo/Redo | ✅ | ✅ | ❌ | ✅ | ✅ |
| Syntax Highlight | ✅ | ✅ | ✅ | ✅ | ✅ |
| File Picker | ✅ | ❌ | ❌ | ❌ | ❌ |
| Auto-save | ✅ | ❌ | ❌ | ❌ | ❌ |
| Tabs | ✅ | ✅ | ❌ | ❌ | ✅ |
| Splits | ✅ | ✅ | ❌ | ✅ | ✅ |
| Multi-cursor | ✅ | ❌ | ❌ | ✅ | ✅ |
| Native LSP | ✅ | ❌ | ❌ | ✅ | ❌ |
| Single Binary | ✅ | ✅ | ✅ | ✅ | ✅ |
| Learning curve | 🟢 seconds | 🔴 months | 🟢 seconds | 🟡 days | 🟢 minutes |

---

## 🏗️ Architecture

Layered, bottom-up († = introduced by the v0.5 work in progress):

| Layer | Package | Responsibility |
|-------|---------|----------------|
| Entry point | `cmd/cmdit` | flags, version, process exit codes † |
| Layout | `internal/tabs` | `SplitContainer` → `TabManager` → one `editor.Model` per tab |
| Editing | `internal/editor` | modes, keys, actions, view, config, LSP integration |
| Text | `internal/buffer` | gap buffer, cursor, undo stack, line index † |
| Viewport | `internal/renderer` | scroll and visible region |
| Rendering † | `internal/render` | styled-line composition measured in terminal cells |
| Highlighting | `internal/highlight` | Chroma lexers and themes |
| File I/O | `internal/fileio` | load/save with encoding and durability rules † |
| Clipboard | `internal/clipboard` | internal buffer + OSC52 publisher † |
| Language server | `internal/lsp` | JSON-RPC 2.0 client over stdio |

The detailed contract (render pipeline, editing invariants, persisted formats,
LSP lifecycle) lives in [`docs/design.md`](docs/design.md). Decisions and their
trade-offs are in [`docs/DECISIONS.md`](docs/DECISIONS.md).

### Technology stack

| Layer | Technology | Reason |
|-------|------------|--------|
| Language | **Go 1.24+** | Single binary, cross-compile, predictable performance |
| TUI | **Bubble Tea + Lip Gloss** | Elm-like architecture, composable components |
| Syntax | **Chroma** | 500+ languages, no CGo, fast |
| Text structure | **Gap buffer** | O(1) for localized edits, simple |
| Cell measurement † | **x/ansi** | ANSI-aware width/cut/truncate, wide characters |
| Clipboard (SSH) † | **OSC52** | Works over SSH without native clipboard access |

### Design decisions

- **Modeless-first**: the editor is always in insertion mode. Commands are accessed via CUA shortcuts or palette.
- **Progressive disclosure**: advanced features are gradually discovered via command palette.
- **Single binary**: native static compilation in Go. Trivial distribution (`scp cmdit server:/usr/local/bin/`).

---

## 🧪 Tests

```bash
# Run all tests (same command CI uses, plus race detector)
go test ./... -race

# Coverage per package
go test ./... -cover

# Static checks
go vet ./...
gofmt -l .        # must print nothing

# Benchmarks (results are informational; recorded in release notes)
go test ./... -bench . -benchmem
```

The suite is the source of truth for what is covered. CI runs it on Ubuntu,
Windows and macOS with the Go version declared in `go.mod`.

---

## 📦 Build

```bash
# Local build
make build          # → bin/cmdit.exe

# Cross-compile (all platforms)
make build-all      # → bin/cmdit-linux-amd64
                    #   bin/cmdit-windows-amd64.exe
                    #   bin/cmdit-darwin-amd64
                    #   bin/cmdit-darwin-arm64

# Tests + lint
make test
make lint
```

---

## 🗺️ Roadmap

| Phase | Status | Description |
|------|--------|-------------|
| 0 | ✅ | Scaffold: Go + Bubble Tea |
| 1 | ✅ | Basic editor: type, save, exit |
| 2 | ✅ | Navigation: arrows, mouse, scroll, viewport |
| 3 | ✅ | Power editing: undo, clipboard, search |
| 4 | ✅ | Command palette |
| 5 | ✅ | Syntax highlighting via Chroma |
| 6 | ✅ | File picker, welcome screen, recent files |
| 7 | ✅ | Auto-save, cross-compile, polish |
| 8 | ✅ | Multiple cursors, tabs, splits, indent guides, LSP |
| 9 | ✅ | Built-in features: auto-close, vim mode, themes, format, keybindings |
| 10 | ✅ | Quality & stability: errors, security, coverage, benchmarks |
| 11 | ✅ | Production: installers, quickstart, cheatsheet |
| 12 | ✅ | Performance optimization: line cache, MoveGapTo O(n), search optimizations |
| 13 | ✅ | Code quality: state structs, file organization, interfaces, error handling |
| 14 | 🚧 | v0.5: render pipeline, editing invariants, durable I/O, OSC52 clipboard, LSP lifecycle, search/navigation, chrome, CLI/version |

---

## Documentos

| Document | Reader |
|----------|--------|
| [`docs/README.md`](docs/README.md) | Documentation index and reading order |
| [`docs/design.md`](docs/design.md) | How the editor works and the contract of the v0.5 work |
| [`docs/DECISIONS.md`](docs/DECISIONS.md) | Why each architecture decision was made |
| [`docs/research/cmdit-improvements.md`](docs/research/cmdit-improvements.md) | External evidence and open gaps |
| [`QUICKSTART.md`](QUICKSTART.md) | First five minutes |
| [`CHEATSHEET.md`](CHEATSHEET.md) | Every shortcut |
| [`CONTRIBUTING.md`](CONTRIBUTING.md) | Development setup and PR process |
| [`SECURITY.md`](SECURITY.md) | Reporting vulnerabilities |
| [`CHANGELOG.md`](CHANGELOG.md) | Release history |

---

## 🤝 Contributing

Contributions are welcome!

1. Fork the repository
2. Create a branch: `git checkout -b feature/name`
3. Commit: `git commit -m "feat: description"`
4. Push: `git push origin feature/name`
5. Open a Pull Request

**Commit conventions:**
`feat:` new feature
`fix:` bug fix
`refactor:` refactoring
`test:` tests
`docs:` documentation
`chore:` maintenance

---

## 📄 License

MIT © 2026 Alexb

---

**cmdit** — *text editor for humans.*