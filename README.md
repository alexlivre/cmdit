# cmdit — Text editor for humans in the terminal

[![Go](https://img.shields.io/badge/Go-1.25+-00ADD8?logo=go)](https://go.dev)
[![UI Engine](https://img.shields.io/badge/UI%20Engine-OpenTUI%20v0.9.19-f5a94f)]()
[![Tests](https://img.shields.io/badge/tests-185%2B%20passing-brightgreen)]()
[![Version](https://img.shields.io/badge/version-v0.5.0-blue)](https://github.com/alexlivre/cmdit/releases)
[![License](https://img.shields.io/badge/license-MIT-blue)](LICENSE)
[![Platforms](https://img.shields.io/badge/platforms-Windows%20%7C%20Linux%20%7C%20macOS-lightgrey)]()

**cmdit** is a terminal text editor made for people — not machines.
Open, type, exit. Works like Notepad. **Zero learning curve.**

Designed to run both on your desktop and via SSH on servers.
Native OpenTUI rendering with CGo-free Go bindings (`purego`) and zero ncurses dependency.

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

## ✨ Features

- ✅ **OpenTUI native UI/UX engine** — Powered by OpenTUI v0.9.19 (Zig + Yoga flexbox + truecolor styled text + native input parser + damage-tracked rendering) via CGo-free Go bindings (`libopentui.so` on Linux, `opentui.dll` on Windows).
- ✅ **File Explorer sidebar** — `Ctrl+B` toggles a collapsible workspace tree; click or Enter to open files in tabs.
- ✅ **7 truecolor themes** — `F6` cycles `dark`, `tokyo-night`, `catppuccin-mocha`, `dracula`, `monokai`, `solarized-dark`, and `light`.
- ✅ **Line operations & Replace All** — Duplicate (`Ctrl+Shift+D`), Delete (`Ctrl+Shift+K`), Move Up/Down (`Alt+Up`/`Alt+Down`), Toggle Comment (`Ctrl+/`), Replace All (`Alt+A`), Bracket Matching, Help Overlay (`F1`).
- ✅ **Atomic cross-platform saves** — Temp-file + sync + safe Windows replace, CRLF/LF preservation, UTF-8 BOM, binary & size checks.
- ✅ **System clipboard** — OpenTUI native clipboard service (Wayland/X11/Win32) with OSC 52 and OS tool fallbacks.
- ✅ **Cross-platform** — Windows (VT console) & Linux (termios) + macOS. Legacy `--engine bubbletea` fallback retained.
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
- ✅ **Word wrap** — `Alt+Z` toggles line wrapping in the viewport.
- ✅ **Format on save** — Automatically formats code on save (`gofmt`, `ruff`/`black`, `rustfmt`, `prettier`, `shfmt`, `taplo`, built-in JSON formatter).
- ✅ **JSON configuration** — `$XDG_CONFIG_HOME/cmdit/config.json` (Linux) or `%APPDATA%\cmdit\config.json` (Windows), with legacy fallback to `~/.cmdit/config.json`.
- ✅ **Customizable keybindings** — Remap any key via `config.json` (applied only in `ModeNormal` so modals are never hijacked).
- ✅ **Verified installers** — `install.sh` (Linux/macOS, user-local `~/.local/bin` + SHA-256 check) and `install.ps1` (Windows PowerShell + SHA-256 check) install both `cmdit` and the pinned OpenTUI `v0.9.19` library.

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
curl -fsSL https://raw.githubusercontent.com/alexlivre/cmdit/main/install.sh | bash
```

> Installs `cmdit` to `~/.local/bin` (or `/usr/local/bin` if writable; override with `INSTALL_DIR`), verifies the release SHA-256 checksum when available, and installs the matching OpenTUI `v0.9.19` native library into `${XDG_DATA_HOME:-~/.local/share}/cmdit/lib`.

### Pre-compiled

Download the binary for your platform from [GitHub Releases](https://github.com/alexlivre/cmdit/releases) and also install the OpenTUI runtime library (`scripts/fetch-opentui.sh` on Linux/macOS or `scripts/fetch-opentui.ps1` on Windows):

```bash
# Linux/macOS
chmod +x cmdit
mv cmdit ~/.local/bin/

# Install OpenTUI v0.9.19 native runtime into ~/.local/share/cmdit/lib
mkdir -p ~/.local/share/cmdit/lib
bash scripts/fetch-opentui.sh /tmp/opentui-cache
cp /tmp/opentui-cache/*/libopentui.* ~/.local/share/cmdit/lib/
rm -rf /tmp/opentui-cache

# Verify
cmdit --check-runtime

# Windows: place cmdit.exe and opentui.dll together in a folder on PATH
```

### Build from source (recommended for latest `main`)

```bash
git clone https://github.com/alexlivre/cmdit.git
cd cmdit
bash scripts/fetch-opentui.sh .opentui-cache   # Linux/macOS (Windows: scripts/fetch-opentui.ps1)
make build
./bin/cmdit --check-runtime
```

> Note: `go install` currently references the Go module path `github.com/alexb/cmdit/cmd/cmdit` and does not bundle `libopentui.so` / `opentui.dll` automatically. Run `scripts/fetch-opentui.*` for the OpenTUI engine, or pass `--engine bubbletea` for the legacy pure-Go fallback.

---

## 🚀 Usage

```bash
# Open a file
cmdit README.md

# Create new file
cmdit new-file.txt

# Open without file (welcome screen)
cmdit

# Open multiple tabs, jump to line, pick theme or read-only mode
cmdit +42 main.go README.md --theme tokyo-night
cmdit --readonly config.json

# Verify version, config path, and OpenTUI native runtime
cmdit --version
cmdit --check-runtime

# Legacy Bubble Tea fallback
cmdit --engine bubbletea main.go
```

For a 5-minute walkthrough see [QUICKSTART.md](QUICKSTART.md); for the full printable table see [CHEATSHEET.md](CHEATSHEET.md).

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
| `Ctrl+Shift+D` | Duplicate line |
| `Ctrl+Shift+K` | Delete line |
| `Alt+Up / Alt+Down` | Move line up / down |
| `Ctrl+/` | Toggle line comment |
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
| `Alt+A` | Replace all (in replace mode) |

### Commands & Tools

| Shortcut | Action |
|---------|--------|
| `Ctrl+P` | Command palette |
| `Ctrl+B` | Toggle file explorer sidebar |
| `F1` | Keyboard shortcuts overlay |
| `F5` | Toggle Vim mode |
| `F6` | Cycle 7 truecolor themes |
| `Alt+Z` | Toggle word wrap |
| `Esc` | Close modal / cancel |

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
| No CGo / ncurses | ✅ | ✅ | ✅ | ✅ | ✅ |
| Learning curve | 🟢 seconds | 🔴 months | 🟢 seconds | 🟡 days | 🟢 minutes |

---

## 🏗️ Architecture

```
cmdit/
├── cmd/cmdit/main.go            # Entry point (OpenTUI default, --engine bubbletea fallback)
├── internal/
│   ├── buffer/                  # Gap buffer + cursor + undo stack + line cache
│   ├── clipboard/               # OpenTUI native clipboard + OSC 52 + OS tool fallbacks
│   ├── command/                 # Command palette + action registry
│   ├── editor/                  # Core editor model, modes, keybindings, config, Vim mode, formatting
│   ├── fileio/                  # Atomic cross-platform load/save/rename (LF/CRLF, BOM, 50 MiB guard)
│   ├── highlight/               # Syntax highlighting via Chroma + 7 truecolor theme palettes
│   ├── lsp/                     # LSP client (JSON-RPC 2.0)
│   ├── opentui/                 # CGo-free purego bindings to OpenTUI v0.9.19 (ABI v2)
│   ├── renderer/                # Legacy viewport (scroll, resize)
│   ├── tabs/                    # Legacy Bubble Tea TabManager + SplitContainer
│   ├── term/                    # Cross-platform terminal layer (POSIX termios/SIGWINCH, Win32 VT)
│   └── ui/                      # OpenTUI flexbox app, scene rendering, input dispatch, file explorer
├── scripts/
│   ├── fetch-opentui.sh         # Fetch pinned OpenTUI native runtime (Linux/macOS)
│   └── fetch-opentui.ps1        # Fetch pinned OpenTUI native runtime (Windows)
├── install.sh / install.ps1     # One-line installers with SHA-256 verification
├── go.mod / go.sum              # Go 1.25+ dependencies
└── Makefile                     # Build, fetch-opentui, check-runtime, test, lint
```

### Technology stack

| Layer | Technology | Reason |
|-------|------------|--------|
| Language | **Go 1.25+** | Fast cross-compile, predictable performance, CGo-free |
| UI Engine | **OpenTUI v0.9.19 (ABI v2 via purego)** | Native Yoga flexbox, truecolor StyledChunks, damage-tracked rendering, native mouse/input/clipboard |
| Legacy Fallback | **Bubble Tea + Lip Gloss** | Available via `--engine bubbletea` without native library |
| Syntax | **Chroma** | 500+ languages, pure Go, fast |
| Text structure | **Gap Buffer** | O(1) localized edits, simple |

### Design decisions

- **Modeless-first**: the editor is always in insertion mode. Commands are accessed via CUA shortcuts or palette.
- **Progressive disclosure**: advanced features are gradually discovered via command palette and `F1` help overlay.
- **CGo-free native runtime**: loads `libopentui.so` / `opentui.dll` / `libopentui.dylib` dynamically via `purego` (no CGo toolchain or ncurses required).

---

## 🧪 Tests

```bash
# Run all tests with race detector and coverage
go test -count=1 -race -cover ./...

# Vet and format check
go vet ./...
gofmt -l .
```

Tests run across Linux, Windows, and macOS on Go 1.25 and 1.26 in CI (config directories are isolated per test via `XDG_CONFIG_HOME` / `APPDATA`).

---

## 📦 Build

```bash
# Fetch pinned OpenTUI v0.9.19 native runtime
make fetch-opentui  # Linux/macOS (Windows: scripts/fetch-opentui.ps1)

# Local build & runtime smoke check
make build          # → bin/cmdit
make check-runtime  # verifies OpenTUI ABI v2 + headless render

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
| 14 | ✅ | OpenTUI v0.9.19 native engine, atomic Win/Linux I/O, native clipboard, explorer, 7 truecolor themes (`v0.5.0`) |

---

## 📚 Documentation

- [QUICKSTART.md](QUICKSTART.md) — 5-minute guide
- [CHEATSHEET.md](CHEATSHEET.md) — shortcut reference
- [CHANGELOG.md](CHANGELOG.md) — release history (`v0.5.0` latest)
- [CONTRIBUTING.md](CONTRIBUTING.md) — contribution workflow
- [SECURITY.md](SECURITY.md) — security policy

---

## 🤝 Contributing

Contributions are welcome! See [CONTRIBUTING.md](CONTRIBUTING.md) for setup and PR guidelines.

---

## 📄 License

MIT © 2026 Alexb

---

**cmdit** — *text editor for humans.*