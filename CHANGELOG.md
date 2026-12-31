# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.5.0] — 2026-12-30

### Added — OpenTUI Native UI/UX Engine & Win/Linux Multiplatform

- **OpenTUI base UI/UX engine (`internal/opentui`, `internal/ui`)** — CGo-free Go binding (`purego`) to OpenTUI v0.9.19 (`libopentui.so` on Linux, `opentui.dll` on Windows, ABI v2). Yoga flexbox scene graph, rounded bordered floating modals, native truecolor `StyledChunk` rendering (zero ANSI roundtrip corruption), hardware cursor sync, mouse hit-testing, native terminal input parsing, bracketed paste, damage-tracked rendering, and window title updates.
- **Cross-platform terminal layer (`internal/term`)** — POSIX termios + `SIGWINCH` on Linux/macOS and Win32 Console VT input/output + resize polling on Windows.
- **Native system clipboard (`internal/clipboard`)** — OpenTUI host clipboard service (Wayland/X11/Win32) with OSC 52 fallback and OS tool fallbacks (`wl-copy`/`wl-paste`, `xclip`, `xsel`, `pbcopy`/`pbpaste`, PowerShell `Get-Clipboard`/`Set-Clipboard`).
- **Collapsible File Explorer sidebar** (`Ctrl+B`) — browse workspace files, expand/collapse directories, click or Enter to open in a tab.
- **New editing commands** — Duplicate Line (`Ctrl+Shift+D`), Delete Line (`Ctrl+Shift+K`), Move Line Up/Down (`Alt+Up`/`Alt+Down`), Toggle Line Comment (`Ctrl+/`), Replace All (`Alt+A`), Bracket Matching highlight, Relative Line Numbers, Document Statistics, Line Ending Toggle (`LF`/`CRLF`).
- **Keyboard Shortcuts overlay** (`F1`) and **7 truecolor themes** (`dark`, `tokyo-night`, `catppuccin-mocha`, `dracula`, `monokai`, `solarized-dark`, `light`).
- **Built-in JSON formatter** and expanded external formatters (`ruff`/`black`, `prettier`, `shfmt`, `taplo`).
- **CLI flags** — `--version`, `--check-runtime`, `--theme`, `--line` / `+N`, `--readonly`, `--engine opentui|bubbletea`, and multi-file tab opening.
- **Runtime installer scripts** — `scripts/fetch-opentui.sh` and `scripts/fetch-opentui.ps1`; updated `install.sh`, `install.ps1`, and `Makefile`.

### Fixed

- **Formatting preserves undo history** — Replaced `undoStack.Clear()` with a single composite undo entry so `Ctrl+Z` reverts formatting.
- **Atomic file saves & line endings (`internal/fileio`)** — Temp-file + sync + safe cross-platform replace on Windows; CRLF/LF detection & preservation; UTF-8 BOM handling; binary file detection; 50 MiB size guard.
- **Cross-platform config path** — Uses `$XDG_CONFIG_HOME/cmdit/config.json` (Linux) and `%APPDATA%\cmdit\config.json` (Windows), with automatic legacy fallback to `~/.cmdit/config.json`.
- **Legacy view ANSI truncation** — Replaced byte-length slicing with ANSI-aware truncation and removed ANSI injection before Chroma tokenization.
- **Modal keybindings** — Custom keybindings now only override in `ModeNormal` so typing in overlays is never hijacked.
- **Welcome screen shortcuts** — `Ctrl+P`, `F5`, `F6`, and `F9` now work directly from the Welcome screen.
- **Clipboard & selection fixes** — Multi-line paste cursor positioning, backwards selection undo offset, `cut()` cursor sync, and full state reset on `openFile()`.
- **OpenTUI interactive startup (`internal/ui`)** — Pump terminal setup until `PumpIdle`/`PumpClosed` before the first frame (preventing silent `OT_INVALID_PHASE` errors), keep `dirty` set on transient phase errors, and clear `InputExpect` flags when the DA1 sentinel reply arrives.
- **POSIX raw terminal stdin (`internal/term`)** — Use `VMIN=1, VTIME=0` instead of `VMIN=0, VTIME=1` so Go's `os.Stdin.Read` no longer turns a 100 ms read timeout into a spurious `io.EOF` that killed keyboard/mouse input.
- **Installers & CI hardening** — `install.sh` now checks `curl`/`unzip`, uses `curl -fsSL`, verifies SHA-256 against `checksums.txt`, cleans all temp files via `mktemp -d` + `trap`, and installs to `~/.local/bin` without requiring `sudo`; `install.ps1` adds SHA-256 verification and `try/finally` cleanup; CI and Release workflows bumped from Go `1.23` to `1.25`; test suites isolate `XDG_CONFIG_HOME`/`APPDATA`/`LOCALAPPDATA` so CI tests never leak `config.json`.

## [0.4.3] — 2026-07-26

### Fixed

- **Multi-cursor** — Refresh and sort cursor `GapPos` after edits; composite undo for multi-cursor backspace/delete/auto-close; rune-safe Ctrl+D occurrence search.
- **Tab** — No longer double-advances the cursor column when inserting spaces.
- **LSP on open** — `NewWithFile` / CLI open now starts the language server (previously only file-picker open did).
- **Format on save** — Keeps the buffer marked dirty if the post-format save fails.
- **Go to Line / Open File** — Ctrl+G bound; command palette `file.open` opens the file picker.
- **PageUp / PageDown** — Implemented viewport paging.
- **Mouse** — Enabled cell motion; click + drag selects text; selection is rendered.
- **LSP shutdown** — Cancel closes pipes and kills the process so `readLoop` always exits; short timeout on shutdown request (fixes CI hangs).

### Changed

- Status bar multi-cursor label uses English (`cursors`).
- Version bump to `v0.4.3`.

## [0.4.2] — 2026-05-01

### Added — Phase 10 & 11: Quality, Stability, Production

- **English translation** — All UI strings, palette commands, status bar, confirm dialogs, welcome screen, and error messages translated to English. README, QUICKSTART, and CHEATSHEET in English.
- **Error handling** — `internal/editor/errors.go` with `showError()` (status bar overlay in red), `logError()` (writes to `~/.cmdit/cmdit.log` with stack trace), and `safeRun()` (panic recovery wrapper).
- **Security** — Path traversal prevention via `filepath.Clean()` in `openFile()`. Escape sequence sanitization test. Filename validation blocks `../` and special characters.
- **Installers** — `install.sh` (Linux/macOS) and `install.ps1` (Windows PowerShell). One-liner install: `curl -sSL .../install.sh | bash` or `irm .../install.ps1 | iex`.
- **Documentation** — `QUICKSTART.md` ("5 minutes to master cmdit"), `CHEATSHEET.md` (complete keyboard shortcut reference).
- **Benchmarks** — 5 benchmarks: `BenchmarkBufferInsert`, `BenchmarkBufferInsertWithCursor`, `BenchmarkRenderSmallFile`, `BenchmarkRenderLargeFile`, `BenchmarkSearchInLargeFile`.
- **Edge case tests** — Binary file handling, empty file, single line 10K chars, undo/redo to empty, multi-cursor dedup, vim mode normal behavior.
- **Welcome screen** — Version display updated to `v0.4.2 — Text editor for humans`.

### Changed

- **Coverage** — Editor: 34% → 46%. Tabs: 22% → 26%. Overall: 36% → 40%.
- **Total tests:** 86+ (was 75). All `go vet` clean.
- **Config tests** — Now use temporary directories (no longer depend on real `~/.cmdit/config.json`).
- **Roadmap** — All 11 phases marked complete.

---

## [0.4.1] — 2026-05-01

### Changed

- **Tab navigation** — `F7` (previous tab) and `F8` (next tab) replace `Ctrl+Tab`/`Ctrl+V`. `Ctrl+V` restored as Paste. Reason: `Ctrl+Tab` captured by terminal emulators, `Ctrl+V` conflicted with paste.
- **First save** — `Ctrl+S` on an unnamed file now opens the "Save As" prompt instead of defaulting to `untitled.txt`.
- **Welcome screen** — Version bumped to `v0.4.1`.

### Added

- **Auto-save toggle** — `F9` toggles auto-save on/off. `[AutoSave]` indicator in status bar. `auto_save_enabled` field in `config.json` (default: true).
- **Config tests** — `AutoSaveEnabled` field tested in roundtrip, defaults, and save/load.

---

## [0.4.0] — 2026-05-01

### Added — Fase 9: Built-in Features

- **Config System** — `~/.cmdit/config.json` with fields: `auto_close_enabled`, `vim_mode`, `format_on_save`, `word_wrap`, `theme`, `keybindings`. Persists all user preferences between sessions.
- **Auto-Close Brackets** — Automatically closes `() [] {} "" '' \`\`` pairs. Smart-skip: typing the closing character skips over the auto-inserted one. Toggle with `F4`.
- **Vim Mode Toggle** — `F5` enables Vim-style modal editing: Normal (`hjkl`, `w`, `b`, `0`, `$`, `gg`, `G`, `x`, `dd`, `yy`, `p`, `P`, `u`, `/`, `v`), Insert (`i`/`I`/`a`/`A`/`o`/`O`), Visual (`y`/`d`), Command (`:w`/`:q`/`:wq`/`:q!`). Count prefix support (`3dd`, `2x`). Built-in, no plugins.
- **Theme Switching** — `F6` cycles through 5 themes in real time: dark, light, monokai, dracula, solarized-dark. Current theme shown in status bar and persisted.
- **Word Wrap** — `Alt+Z` toggles line wrapping at the viewport width. Soft-wrap with smart word-boundary breaks.
- **Format on Save** — Automatically formats code on save using external formatters: `gofmt` (Go), `black` (Python), `rustfmt` (Rust). Silently falls back if formatter is not installed.
- **Custom Keybindings** — Remap any key to any action via `config.json` keybindings map. Overrides default key dispatch. Configurable without editing source code.

### Changed

- **Plan v2.0** — Development plan restructured: Phase 9 (built-in features) replaces Lua plugins. New Phase 10 (quality & stability). Phase 11 (production) renumbered from old Phase 10.
- **Total tests:** 73 (was 65)

---

## [0.3.1] — 2026-04-30

### Fixed

- **tea.Quit propagation** — When closing the last tab via confirm dialog (`Ctrl+W` → `S`/`D`), the `tea.Quit` command was lost because `delegateToEditor` returned `nil` instead of the editor's command. Fixed by propagating `cmd` from the editor after tab closure.
- **Ctrl+Tab key mapping** — Changed from `ctrl+tab` to also accept `ctrl+v` (BubbleTea v1.3.10 limitation — both map to the same key code on Windows). Removed non-functional `ctrl+shift+tab` handler (same issue).
- **gofmt compliance** — All 9 source files reformatted with `gofmt -w .` for consistent line endings across platforms. CI Lint job now passes.

### Added

- **6 flow tests** — New `internal/tabs/flow_test.go` covering all tab close scenarios: save+close, discard+close, cancel, new tab, clean tab close, Ctrl+Tab cycling. Total tests: 65 (was 59).

## [0.3.0] — 2026-04-30

### Added — Phase 8: Power Features

- **Tabs** — `Ctrl+T` opens a new tab, `Ctrl+W` closes the current tab (with confirmation if modified), `Ctrl+Tab` cycles tabs, `Ctrl+1-9` jumps to a specific tab. Tab bar shows filename and modified indicator (●). New `internal/tabs/` package with `TabManager` implementing `tea.Model`.
- **Multi-cursor editing** — `Ctrl+D` adds the next occurrence of the word under the cursor as an extra cursor, `Escape` clears all extra cursors. Typing, backspace, delete, enter, and tab work across all cursors simultaneously. Status bar shows cursor count.
- **Indent guides** — Subtle vertical lines (│) at each 4-space indent level, rendered in the left margin. Helps visualize code block hierarchy.
- **Splits** — `Ctrl+\` creates a horizontal split with a new `TabManager` on the right. Click to focus a pane, `Ctrl+\` toggles focus. Active border highlighted in orange. New `SplitContainer` in `internal/tabs/` supports single-pane and split modes.
- **LSP client** — New `internal/lsp/` package with JSON-RPC 2.0 client over stdio. Automatically starts `gopls` for Go files (extensible to Python, Rust, TypeScript). Sends `textDocument/didChange` on every edit. Receives `publishDiagnostics` and shows error (✗) and warning (⚠) counts in the status bar.

### Changed

- **Refactored editor** — `editor.go` split into 4 files: `editor.go` (Model, core), `view.go` (rendering), `keys.go` (key dispatch), `actions.go` (commands). Reduced from 1613 lines to ~650 + 440 + 700 + 260.
- **Architecture** — `main.go` now creates a `SplitContainer` wrapping a `TabManager` wrapping `editor.Model`. Container hierarchy: `SplitContainer` → `TabManager` → `editor.Model`.

## [0.2.0] — 2026-04-26

### Added

- **Rename file** — `F2` renames the current file with inline input bar. Also accessible via command palette (`file.rename`). Auto-saves before rename if file is dirty. Cross-platform validation for invalid characters and empty names.

### Fixed

- **Command palette shortcut** — Changed from `Ctrl+Shift+P` to `Ctrl+P`. The original shortcut was undetectable because the terminal ASCII protocol cannot distinguish `Ctrl+Shift+letter` from `Ctrl+letter` (both send the same control byte). `Ctrl+P` is the VS Code / Sublime Text standard.
- **Save As shortcut** — Changed from `Ctrl+Shift+S` to `F3`. Same limitation as above. Function keys work universally via escape sequences. Also fixed palette handler for `file.save-as` action.
- **Paleta de comandos** — Added missing `file.save-as` handler in `executeAction()` so Save As works when selected via command palette.

## [0.1.0] — 2026-04-26

### Added

- **Modeless TUI editor** — No modes, no learning curve. Type immediately.
- **Gap buffer** — Efficient in-memory text storage with O(1) insertions
- **Cursor navigation** — Arrow keys, Home/End, Ctrl+Arrow for word jumps
- **Mouse support** — Click to position cursor, drag to select, scroll to navigate
- **Undo/Redo** — Unlimited history (Ctrl+Z / Ctrl+Y)
- **Clipboard** — Copy, cut, paste (Ctrl+C / Ctrl+X / Ctrl+V)
- **Syntax highlighting** — 50+ languages via Chroma. Auto-detects language.
- **5 color themes** — Dark, light, monokai, dracula, solarized
- **Command palette** — Ctrl+P for fuzzy search of all commands
- **File operations** — Open (Ctrl+O), Save (Ctrl+S), Save As (F3)
- **File picker** — Navigate directories to open files
- **Welcome screen** — Shows recent files and shortcuts on startup
- **Search** — Ctrl+F to search within the file
- **Replace** — Ctrl+H to search and replace
- **Auto-save** — Automatically saves every 30 seconds
- **Confirmation dialog** — Warns before quitting with unsaved changes
- **Cross-platform** — Windows, Linux, macOS. Single binary, zero dependencies.
- **Go vet** — All code passes `go vet ./...`
- **59 tests** — Unit tests across 5 packages with race detection

### Architecture

- **Language:** Go 1.23+
- **TUI Framework:** Bubble Tea + Lip Gloss (charm.sh)
- **Syntax:** Chroma v2
- **Structure:** Elm-like (Model/Update/View)
- **Buffer:** Gap buffer v1 (Rope planned for v2)

[0.3.1]: https://github.com/alexlivre/cmdit/releases/tag/v0.3.1
[0.3.0]: https://github.com/alexlivre/cmdit/releases/tag/v0.3.0
[0.2.0]: https://github.com/alexlivre/cmdit/releases/tag/v0.2.0
[0.1.0]: https://github.com/alexlivre/cmdit/releases/tag/v0.1.0
