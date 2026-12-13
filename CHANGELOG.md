# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.5.0] — 2026-12-13

### Added (0.5.0)

- **Rendering pipeline** — new `internal/render` package composes styled lines
  from plain text + spans and measures/cuts/pads in terminal cells with
  `x/ansi`. Syntax, selection, search, tabs and indent guides share the same
  pipeline; ANSI text is never sliced with `len`/`[]rune`. Control characters
  are drawn as caret notation, wide runes are never split, word wrap tracks a
  sub-row so the cursor stays visible, and the syntax tokenization is cached
  per line (invalidated by text/language/theme).
- **Editing invariants** — a selection is replaced by typing, Enter, Tab,
  paste and auto-close; Backspace/Delete join lines; multi-cursor paste is one
  undo unit; typing and backspace coalesce into blocks of up to 200 runes;
  `modified` is derived from the save point; Shift+arrows/Home/End/click extend
  a selection from an anchor.
- **Durable I/O** — `fileio.LoadDocument`/`SaveDocument` detect and preserve
  EOL (LF/CRLF) and UTF-8 BOM, refuse NUL/invalid UTF-8 files, write to a
  temporary file in the same directory and rename atomically, preserve the
  original mode, and detect external changes via size/mtime.
- **OSC52 clipboard** — copies are published to the terminal clipboard on
  `stderr` when it is a terminal, with `osc52_enabled` and
  `osc52_max_bytes`; the internal clipboard remains the paste source and never
  exceeds the cap silently.
- **Search/navigation** — live case-insensitive search over a cached rune
  index, explicit Find/Replace focus with `Tab`, `Up`/`Down` match navigation
  with wrap-around, single-match replace on `Enter`, palette `Replace All` as
  one undo unit, two-line scrolloff, and a pass-through mode above one million
  runes (`Enter to search`).
- **LSP lifecycle** — asynchronous start (`tea.Cmd`), diagnostics filtered by
  normalized URI, `didChange` debounced to one send per 120 ms window,
  `lsp_enabled`, server-exit cleanup, and full shutdown when closing a tab or
  quitting.
- **CLI and containers** — `--version`/`--help`/unknown-flag exit 2, version
  injected with `-ldflags -X main.version=<tag>`, one tab per file argument,
  new tabs/panes receive the current size, container-level autosave (one tick),
  global Save All/Discard/Cancel quit dialog, welcome screen `1`–`5`/`Enter`,
  file picker with `../` and directories-first ordering, safe keybindings
  (only `ctrl`/`alt`/`F1`–`F12`), panic recovery logging to
  `~/.cmdit/cmdit.log`, and architecture-aware installers.
- **Buffer** — line-start index maintained on every mutation; `LineStart` and
  `LineCount` are O(1), `Line(i)` is O(line), and `LineCol`/`Index` no longer
  scan the file.
- **Recent files** — `~/.cmdit/recent.json` is JSON v1 with absolute paths and
  `opened_at`; the legacy newline format is migrated, invalid JSON is ignored,
  and writes are atomic with `0600`.
- **Release/CI** — CI reads the Go version from `go.mod`, runs `-race` on
  Ubuntu, gates `gofmt`/`go vet`/`go build`, and the release injects the tag
  into all six binaries plus checksums.

### Changed (0.5.0)

- **Undo model** — operations now store `Pos`/`Old`/`New` instead of
  `insert`/`delete` commands; undo/redo restore replacements of any length,
  composite units are atomic, and the save point is a monotonic unit ID.
- **Module path** — aligned with the published repository (`github.com/alexlivre/cmdit`)
  (all imports, installers and docs).
- **Version** — `editor.Version` was removed; the binary reports the build
  version (`dev` locally, the tag in releases).
- **Rendering of the UI** — tab bar and status bar are measured/truncated in
  cells; the tab bar keeps the active tab visible and shows `+N`; the status
  bar is exactly one line with fixed field priority; errors replace the hints
  segment.
- **Config** — new defaults `osc52_enabled=true`, `osc52_max_bytes=65536`,
  `lsp_enabled=true`; config/log/recent files and `~/.cmdit` use `0600`/`0700`.
- **Dead code removed** — `state.go`, `interfaces.go`, the parallel
  `PaletteModel`/`Execute`, and `safeRun`; the editor uses the shared
  `command.Registry` with a Unicode filter.
- **Docs** — README rewritten as the truthful entry point; `CHEATSHEET.md` is
  canonical for shortcuts; `docs/README.md` is the index; historical plans and
  bug reports moved to `docs/history/` (non-normative).

### Fixed (0.5.0)

- **Render corruption** — selection/search/indent guides/wrap/scroll no longer
  index styled strings by byte or slice ANSI.
- **Line joins** — Backspace at column 0 and Delete at end of line move the
  cursor to the correct column, including multibyte text.
- **Selection/paste** — paste over a selection replaces it instead of
  appending; copy keeps the selection; cut clears it.
- **Save point** — undoing back to the saved state clears `modified`; redoing
  past it marks the buffer dirty; typing after save no longer coalesces into
  the saved unit.
- **Format on save** — formats once, writes once, records one undo unit,
  preserves history, and applies a 2 s timeout.
- **Autosave** — one scheduler in the container; inactive tabs are saved;
  external changes are skipped with a visible message.
- **Tabs/panes** — new tabs and split panes get the current size without a
  terminal resize; `Ctrl+Q` considers every dirty tab.
- **LSP** — opening a file no longer blocks on `initialize`; diagnostics from
  another file are ignored; processes/tickers are not left behind on close.
- **CLI** — nonexistent file arguments open an empty buffer with the given
  path; repeated arguments open independent tabs.

### Coverage (recorded at release time)

`go test ./... -cover` (Windows/amd64, Go 1.27.4):

| Package | Coverage |
|---------|----------|
| `cmd/cmdit` | 43.3% |
| `internal/buffer` | 82.5% |
| `internal/clipboard` | 100.0% |
| `internal/command` | 100.0% |
| `internal/editor` | 57.5% |
| `internal/fileio` | 77.1% |
| `internal/highlight` | 59.3% |
| `internal/lsp` | 45.9% |
| `internal/render` | 82.6% |
| `internal/renderer` | 77.1% |
| `internal/tabs` | 54.5% |

## [0.4.3] — 2026-07-26

### Fixed (0.4.3)

- **Multi-cursor** — Refresh and sort cursor `GapPos` after edits; composite undo for multi-cursor backspace/delete/auto-close; rune-safe Ctrl+D occurrence search.
- **Tab** — No longer double-advances the cursor column when inserting spaces.
- **LSP on open** — `NewWithFile` / CLI open now starts the language server (previously only file-picker open did).
- **Format on save** — Keeps the buffer marked dirty if the post-format save fails.
- **Go to Line / Open File** — Ctrl+G bound; command palette `file.open` opens the file picker.
- **PageUp / PageDown** — Implemented viewport paging.
- **Mouse** — Enabled cell motion; click + drag selects text; selection is rendered.
- **LSP shutdown** — Cancel closes pipes and kills the process so `readLoop` always exits; short timeout on shutdown request (fixes CI hangs).

### Changed (0.4.3)

- Status bar multi-cursor label uses English (`cursors`).
- Version bump to `v0.4.3`.

## [0.4.2] — 2026-05-01

### Added (0.4.2) — Phase 10 & 11: Quality, Stability, Production

- **English translation** — All UI strings, palette commands, status bar, confirm dialogs, welcome screen, and error messages translated to English. README, QUICKSTART, and CHEATSHEET in English.
- **Error handling** — `internal/editor/errors.go` with `showError()` (status bar overlay in red), `logError()` (writes to `~/.cmdit/cmdit.log` with stack trace), and `safeRun()` (panic recovery wrapper).
- **Security** — Path traversal prevention via `filepath.Clean()` in `openFile()`. Escape sequence sanitization test. Filename validation blocks `../` and special characters.
- **Installers** — `install.sh` (Linux/macOS) and `install.ps1` (Windows PowerShell). One-liner install: `curl -sSL .../install.sh | bash` or `irm .../install.ps1 | iex`.
- **Documentation** — `QUICKSTART.md` ("5 minutes to master cmdit"), `CHEATSHEET.md` (complete keyboard shortcut reference).
- **Benchmarks** — 5 benchmarks: `BenchmarkBufferInsert`, `BenchmarkBufferInsertWithCursor`, `BenchmarkRenderSmallFile`, `BenchmarkRenderLargeFile`, `BenchmarkSearchInLargeFile`.
- **Edge case tests** — Binary file handling, empty file, single line 10K chars, undo/redo to empty, multi-cursor dedup, vim mode normal behavior.
- **Welcome screen** — Version display updated to `v0.4.2 — Text editor for humans`.

### Changed (0.4.2)

- **Coverage** — Editor: 34% → 46%. Tabs: 22% → 26%. Overall: 36% → 40%.
- **Total tests:** 86+ (was 75). All `go vet` clean.
- **Config tests** — Now use temporary directories (no longer depend on real `~/.cmdit/config.json`).
- **Roadmap** — All 11 phases marked complete.

---

## [0.4.1] — 2026-05-01

### Changed (0.4.1)

- **Tab navigation** — `F7` (previous tab) and `F8` (next tab) replace `Ctrl+Tab`/`Ctrl+V`. `Ctrl+V` restored as Paste. Reason: `Ctrl+Tab` captured by terminal emulators, `Ctrl+V` conflicted with paste.
- **First save** — `Ctrl+S` on an unnamed file now opens the "Save As" prompt instead of defaulting to `untitled.txt`.
- **Welcome screen** — Version bumped to `v0.4.1`.

### Added (0.4.1)

- **Auto-save toggle** — `F9` toggles auto-save on/off. `[AutoSave]` indicator in status bar. `auto_save_enabled` field in `config.json` (default: true).
- **Config tests** — `AutoSaveEnabled` field tested in roundtrip, defaults, and save/load.

---

## [0.4.0] — 2026-05-01

### Added (0.4.0) — Fase 9: Built-in Features

- **Config System** — `~/.cmdit/config.json` with fields: `auto_close_enabled`, `vim_mode`, `format_on_save`, `word_wrap`, `theme`, `keybindings`. Persists all user preferences between sessions.
- **Auto-Close Brackets** — Automatically closes `() [] {} "" '' \`\`` pairs. Smart-skip: typing the closing character skips over the auto-inserted one. Toggle with `F4`.
- **Vim Mode Toggle** — `F5` enables Vim-style modal editing: Normal (`hjkl`, `w`, `b`, `0`, `$`, `gg`, `G`, `x`, `dd`, `yy`, `p`, `P`, `u`, `/`, `v`), Insert (`i`/`I`/`a`/`A`/`o`/`O`), Visual (`y`/`d`), Command (`:w`/`:q`/`:wq`/`:q!`). Count prefix support (`3dd`, `2x`). Built-in, no plugins.
- **Theme Switching** — `F6` cycles through 5 themes in real time: dark, light, monokai, dracula, solarized-dark. Current theme shown in status bar and persisted.
- **Word Wrap** — `Alt+Z` toggles line wrapping at the viewport width. Soft-wrap with smart word-boundary breaks.
- **Format on Save** — Automatically formats code on save using external formatters: `gofmt` (Go), `black` (Python), `rustfmt` (Rust). Silently falls back if formatter is not installed.
- **Custom Keybindings** — Remap any key to any action via `config.json` keybindings map. Overrides default key dispatch. Configurable without editing source code.

### Changed (0.4.0)

- **Plan v2.0** — Development plan restructured: Phase 9 (built-in features) replaces Lua plugins. New Phase 10 (quality & stability). Phase 11 (production) renumbered from old Phase 10.
- **Total tests:** 73 (was 65)

---

## [0.3.1] — 2026-04-30

### Fixed (0.3.1)

- **tea.Quit propagation** — When closing the last tab via confirm dialog (`Ctrl+W` → `S`/`D`), the `tea.Quit` command was lost because `delegateToEditor` returned `nil` instead of the editor's command. Fixed by propagating `cmd` from the editor after tab closure.
- **Ctrl+Tab key mapping** — Changed from `ctrl+tab` to also accept `ctrl+v` (BubbleTea v1.3.10 limitation — both map to the same key code on Windows). Removed non-functional `ctrl+shift+tab` handler (same issue).
- **gofmt compliance** — All 9 source files reformatted with `gofmt -w .` for consistent line endings across platforms. CI Lint job now passes.

### Added (0.3.1)

- **6 flow tests** — New `internal/tabs/flow_test.go` covering all tab close scenarios: save+close, discard+close, cancel, new tab, clean tab close, Ctrl+Tab cycling. Total tests: 65 (was 59).

## [0.3.0] — 2026-04-30

### Added (0.3.0) — Phase 8: Power Features

- **Tabs** — `Ctrl+T` opens a new tab, `Ctrl+W` closes the current tab (with confirmation if modified), `Ctrl+Tab` cycles tabs, `Ctrl+1-9` jumps to a specific tab. Tab bar shows filename and modified indicator (●). New `internal/tabs/` package with `TabManager` implementing `tea.Model`.
- **Multi-cursor editing** — `Ctrl+D` adds the next occurrence of the word under the cursor as an extra cursor, `Escape` clears all extra cursors. Typing, backspace, delete, enter, and tab work across all cursors simultaneously. Status bar shows cursor count.
- **Indent guides** — Subtle vertical lines (│) at each 4-space indent level, rendered in the left margin. Helps visualize code block hierarchy.
- **Splits** — `Ctrl+\` creates a horizontal split with a new `TabManager` on the right. Click to focus a pane, `Ctrl+\` toggles focus. Active border highlighted in orange. New `SplitContainer` in `internal/tabs/` supports single-pane and split modes.
- **LSP client** — New `internal/lsp/` package with JSON-RPC 2.0 client over stdio. Automatically starts `gopls` for Go files (extensible to Python, Rust, TypeScript). Sends `textDocument/didChange` on every edit. Receives `publishDiagnostics` and shows error (✗) and warning (⚠) counts in the status bar.

### Changed (0.3.0)

- **Refactored editor** — `editor.go` split into 4 files: `editor.go` (Model, core), `view.go` (rendering), `keys.go` (key dispatch), `actions.go` (commands). Reduced from 1613 lines to ~650 + 440 + 700 + 260.
- **Architecture** — `main.go` now creates a `SplitContainer` wrapping a `TabManager` wrapping `editor.Model`. Container hierarchy: `SplitContainer` → `TabManager` → `editor.Model`.

## [0.2.0] — 2026-04-26

### Added (0.2.0)

- **Rename file** — `F2` renames the current file with inline input bar. Also accessible via command palette (`file.rename`). Auto-saves before rename if file is dirty. Cross-platform validation for invalid characters and empty names.

### Fixed (0.2.0)

- **Command palette shortcut** — Changed from `Ctrl+Shift+P` to `Ctrl+P`. The original shortcut was undetectable because the terminal ASCII protocol cannot distinguish `Ctrl+Shift+letter` from `Ctrl+letter` (both send the same control byte). `Ctrl+P` is the VS Code / Sublime Text standard.
- **Save As shortcut** — Changed from `Ctrl+Shift+S` to `F3`. Same limitation as above. Function keys work universally via escape sequences. Also fixed palette handler for `file.save-as` action.
- **Paleta de comandos** — Added missing `file.save-as` handler in `executeAction()` so Save As works when selected via command palette.

## [0.1.0] — 2026-04-26

### Added (0.1.0)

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
