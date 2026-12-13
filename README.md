# cmdit — Text editor for humans in the terminal

[![Go](https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go)](https://go.dev)
[![Version](https://img.shields.io/badge/version-v0.5.0-blue)](https://github.com/alexlivre/cmdit/releases)
[![License](https://img.shields.io/badge/license-MIT-blue)](LICENSE)
[![Platforms](https://img.shields.io/badge/platforms-Windows%20%7C%20Linux%20%7C%20macOS-lightgrey)]()

**cmdit** is a modeless terminal text editor: open, type, save, quit. It uses
familiar CUA shortcuts, works with the mouse, and ships as a single binary for
desktop and SSH sessions.

The v0.5.0 release rebuilt the parts that protect your work: rendering is
measured in terminal cells, edits follow editor invariants, saves are atomic,
and the file on disk keeps its original bytes (BOM and line endings) unless you
change them.

---

## What it does

- **Modeless editing** — type immediately; no Normal/Insert modes unless you
  enable Vim mode.
- **Safe saves** — temporary file + rename, original permissions, CRLF/LF and
  UTF-8 BOM preserved, trailing newline preserved. Binary or invalid UTF-8
  files are refused instead of being corrupted.
- **External-change protection** — if the file changed on disk, the editor asks
  before overwriting. Autosave never overwrites an externally changed file.
- **Correct rendering** — syntax, selection, search, indent guides, tabs and
  horizontal scroll are composed as styled spans and measured in cells. Wide
  characters are never split. Control characters in files are drawn as `^X`
  instead of being sent to the terminal.
- **Editing invariants** — selection is replaced by typing/paste; Backspace and
  Delete join lines correctly; paste applies to every cursor as one undo unit;
  undo coalesces typing and backspace blocks and knows the save point.
- **Search** — live, case-insensitive search over a cached rune index, with
  `Up`/`Down` navigation, single-match replace and a palette action for
  Replace All.
- **Clipboard** — internal clipboard is the paste source; copies are also
  published to the system clipboard via OSC52 when the terminal supports it.
- **LSP** — asynchronous start, diagnostics filtered by file URI, debounced
  `didChange` (120 ms), and full shutdown when a tab closes.
- **Tabs and splits** — new tabs/panes receive the current terminal size; the
  tab bar is cell-aware and keeps the active tab visible.
- **CLI** — `--version`, `--help`, multiple files (one tab per file), and
  `-ldflags` version injection for releases.
- **Config and recent files** — `~/.cmdit/config.json` and
  `~/.cmdit/recent.json` (JSON v1, legacy newline format is migrated).

## Princípio central

The buffer is the source of truth. Styling, selection, search and tabs are
applied to rune indices before any ANSI is emitted, and every visual decision
is measured in terminal cells — never by byte length. That is what keeps wide
characters, tabs, wrapping and the cursor aligned.

## Non-goals for this release

- Rope/piece-table text storage, treesitter highlighting, and autocomplete.
- Plugins, native (CGo) clipboard access, or reading the clipboard through
  OSC52.
- Incremental LSP positions (UTF-16) and shared LSP servers per project root.
- Session restore/crash recovery, multiple windows, visual redesign,
  internationalization, and regex search.
- Bubble Tea v2 migration.

---

## Installation

### One-liner

**Windows (PowerShell):**

```powershell
irm https://raw.githubusercontent.com/alexlivre/cmdit/main/install.ps1 | iex
```

The installer detects `PROCESSOR_ARCHITECTURE` (`ARM64`, `AMD64`); a 32-bit
Windows build is not published and fails with a clear message.

**Linux / macOS:**

```bash
curl -sSL https://raw.githubusercontent.com/alexlivre/cmdit/main/install.sh | bash
```

`install.sh` supports `amd64` and `arm64`.

### Go install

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

## Usage

```bash
cmdit                    # welcome screen
cmdit main.go            # open one file
cmdit a.go b.md c.txt    # one tab per file, first tab active
cmdit --version          # cmdit <version>
cmdit --help             # usage, examples, essential shortcuts
```

A nonexistent path opens an empty buffer with that name; saving creates the
file. Unknown flags print usage to stderr and exit 2.

### Welcome screen

- `1`–`5` open a recent file.
- `Enter` creates a new empty buffer.
- Typing starts a new buffer immediately.

### Essential shortcuts

| Shortcut | Action |
|---------|--------|
| `Ctrl+S` | Save |
| `Ctrl+Q` | Quit (global confirmation when any tab is dirty) |
| `Ctrl+O` | Open file |
| `Ctrl+P` | Command palette |
| `Ctrl+Z` / `Ctrl+Y` | Undo / redo |
| `Ctrl+C` / `Ctrl+X` / `Ctrl+V` | Copy / cut / paste |
| `Ctrl+F` / `Ctrl+H` | Find / replace |
| `Ctrl+G` | Go to line |
| `Ctrl+T` / `Ctrl+W` | New tab / close tab |
| `F7` / `F8` | Previous / next tab |
| `Ctrl+1`–`Ctrl+9` | Jump to tab |
| `Ctrl+\` | Split / switch pane |
| `F2` / `F3` | Rename file / Save As |
| `F4` / `F5` / `F6` | Toggle auto-close / Vim mode / theme |
| `Alt+Z` | Toggle word wrap |

Selection: `Shift`+arrows, `Shift`+`Home`/`End`, or `Shift`+click. Copy keeps
the selection; cut removes it; typing or pasting replaces it.

Search bar: `Tab` switches between `Find` and `Replace`; `Up`/`Down` navigate
matches; `Enter` in `Replace` replaces the current match. On buffers above one
million runes, live search is disabled and the bar shows “Enter to search”.
Replace All is the palette action `search.replace-all` (no default shortcut).

The complete list is in [`CHEATSHEET.md`](CHEATSHEET.md).

---

## Configuration

`~/.cmdit/config.json` (created with `0600`; the directory with `0700`):

```json
{
  "auto_close_enabled": true,
  "vim_mode": false,
  "format_on_save": false,
  "word_wrap": false,
  "auto_save_enabled": true,
  "theme": "dark",
  "keybindings": {},
  "osc52_enabled": true,
  "osc52_max_bytes": 65536,
  "lsp_enabled": true
}
```

- Missing fields use the defaults above; unknown fields are ignored.
- Invalid JSON falls back to defaults and is logged.
- Custom keybindings only accept `ctrl`/`alt` combinations or `F1`–`F12`;
  plain letters are ignored so they can never swallow typing.
- `format_on_save` formats with `gofmt`, `black`, or `rustfmt` (2 s timeout).
  A formatter failure saves the original text; the formatted text is one undo
  unit and the file is written once.
- `osc52_enabled` publishes copies to the terminal clipboard on `stderr` when
  `stderr` is a terminal. Text above `osc52_max_bytes` stays in the internal
  clipboard and the status bar reports the limit. The clipboard is never read.

`~/.cmdit/recent.json` is JSON v1 with up to 10 absolute paths. The legacy
newline-separated format is read and rewritten as JSON on the next save.

`~/.cmdit/cmdit.log` is append-only, `0600`, and receives errors and recovered
panics (including a stack trace).

---

## Architecture

| Layer | Package | Responsibility |
|-------|---------|----------------|
| Entry point | `cmd/cmdit` | flags, version injection, panic recovery, exit codes |
| Layout | `internal/tabs` | `SplitContainer` → `TabManager` → one `editor.Model` per tab |
| Editing | `internal/editor` | modes, keys, actions, view, config, LSP integration |
| Text | `internal/buffer` | gap buffer, cursor, line index, undo units |
| Rendering | `internal/render` | styled-line composition measured in terminal cells |
| Viewport | `internal/renderer` | scroll, word-wrap sub-row |
| Highlighting | `internal/highlight` | Chroma lexers and themes |
| File I/O | `internal/fileio` | EOL/BOM detection, binary refusal, atomic save |
| Clipboard | `internal/clipboard` | internal buffer + OSC52 publisher |
| Language server | `internal/lsp` | JSON-RPC 2.0 client over stdio |

The contract lives in [`docs/design.md`](docs/design.md); the rationale and
trade-offs are in [`docs/DECISIONS.md`](docs/DECISIONS.md). The documentation
index is [`docs/README.md`](docs/README.md).

---

## Tests and checks

```bash
go test ./... -race      # CI also runs this on Ubuntu
go test ./... -cover     # coverage per package
go vet ./...
go build ./...
gofmt -l .               # must print nothing on a clean checkout
go test ./... -bench . -benchmem
```

CI runs on Ubuntu, Windows and macOS using the Go version declared in
`go.mod`. Coverage numbers are recorded in the release notes, not promised
here; the suite is the source of truth for what is covered.

Manual smoke checklist for a release:

1. Open a UTF-8 file with accents, CJK and tabs; select with mouse and Shift.
2. Search for a term inside a highlighted string; scroll horizontally.
3. Enable wrap, move to the end of a long line, and confirm the cursor stays
   visible.
4. Save a CRLF file, reopen it, and compare bytes.
5. Copy text and paste it into another application (OSC52).
6. Open three tabs, modify them, and exercise Save All / Discard / Cancel.
7. Open a `.go` file and close the tab; confirm no `gopls` process survives.

---

## Build

```bash
make build        # bin/cmdit.exe (Windows)
make test
make lint
make build-all    # linux/darwin/windows binaries
```

Release builds inject the tag with
`-ldflags "-X main.version=<tag>"`; without it the binary reports `dev`.

---

## Documentos

| Document | Purpose |
|----------|---------|
| [`docs/README.md`](docs/README.md) | Documentation index and reading order |
| [`docs/design.md`](docs/design.md) | How the editor works and the v0.5 contract |
| [`docs/DECISIONS.md`](docs/DECISIONS.md) | Why each decision was made |
| [`docs/research/cmdit-improvements.md`](docs/research/cmdit-improvements.md) | External evidence and gaps |
| [`QUICKSTART.md`](QUICKSTART.md) | First five minutes |
| [`CHEATSHEET.md`](CHEATSHEET.md) | Complete shortcut reference |
| [`CONTRIBUTING.md`](CONTRIBUTING.md) | Development setup and PR process |
| [`SECURITY.md`](SECURITY.md) | Reporting vulnerabilities |
| [`CHANGELOG.md`](CHANGELOG.md) | Release history |
| [`docs/history/`](docs/history/) | Historical plans and bug reports (non-normative) |

---

## Contributing

1. Fork the repository.
2. Create a branch: `git checkout -b feature/name`.
3. Run `go test ./... -race`, `go vet ./...`, `go build ./...` and
   `gofmt -l .`.
4. Commit with a conventional message (`feat:`, `fix:`, `refactor:`, `test:`,
   `docs:`, `chore:`).
5. Open a Pull Request.

---

## License

MIT © 2026 Alexb

**cmdit** — *text editor for humans.*
