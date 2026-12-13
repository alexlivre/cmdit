# cmdit — Shortcut cheatsheet

This is the canonical list of shortcuts. The README keeps only the essentials.

## File

| Shortcut | Action |
|---------|--------|
| `Ctrl+S` | Save |
| `Ctrl+O` | Open file |
| `F3` | Save as |
| `F2` | Rename file |
| `F9` | Toggle auto-save |
| `Ctrl+Q` | Quit (global dialog when any tab is dirty) |

## Tabs and splits

| Shortcut | Action |
|---------|--------|
| `Ctrl+T` | New tab |
| `Ctrl+W` | Close tab |
| `F8` | Next tab |
| `F7` | Previous tab |
| `Ctrl+1` … `Ctrl+9` | Jump to tab N |
| `Ctrl+\` | Create split / toggle focused pane |

## Editing

| Shortcut | Action |
|---------|--------|
| `Ctrl+Z` | Undo (typing and backspace blocks coalesce) |
| `Ctrl+Y` | Redo |
| `Ctrl+C` | Copy selection (or current line); keeps the selection |
| `Ctrl+X` | Cut selection (or current line); clears the selection |
| `Ctrl+V` | Paste (replaces a selection; applies at every cursor) |
| `Ctrl+A` | Select all |
| `Backspace` | Delete character left; at column 0 joins the previous line |
| `Delete` | Delete character right; at end of line joins the next line |
| `Tab` | Insert 4 spaces |
| `Enter` | Insert newline (replaces a selection) |
| `Ctrl+D` | Add cursor at the next occurrence |
| `Esc` | Clear extra cursors, then the selection |

## Selection

| Shortcut | Action |
|---------|--------|
| `Shift+↑↓←→` | Extend selection from the anchor |
| `Shift+Home` / `Shift+End` | Extend to line start/end |
| `Shift+click` | Extend selection to the click |
| Mouse drag | Free selection |
| `Ctrl+A` | Select all |

## Navigation

| Shortcut | Action |
|---------|--------|
| `↑ ↓ ← →` | Move cursor |
| `Ctrl+←` / `Ctrl+→` | Jump word |
| `Home` / `End` | Line start/end |
| `Ctrl+Home` / `Ctrl+End` | File start/end |
| `PageUp` / `PageDown` | Scroll page |
| Mouse click | Position cursor |
| Mouse scroll | Scroll vertically |

The cursor keeps a two-line margin (or `height/4` in short terminals) when the
file is taller than the viewport.

## Search and replace

| Shortcut | Action |
|---------|--------|
| `Ctrl+F` | Find |
| `Ctrl+H` | Find and replace |
| `Tab` (replace mode) | Switch focus between Find and Replace |
| `Up` / `Down` | Previous / next match (wraps around) |
| `Enter` (find) | Next match |
| `Enter` (replace) | Replace the current match and advance |
| `Esc` | Close search |
| Palette `search.replace-all` | Replace every occurrence in one undo unit |

Search is case-insensitive and live up to one million runes. Above that limit,
press `Enter` to search; the bar shows “Enter to search”.

## Tools

| Shortcut | Action |
|---------|--------|
| `Ctrl+P` | Command palette |
| `F4` | Toggle auto-close brackets |
| `F5` | Toggle Vim mode |
| `F6` | Next theme |
| `Alt+Z` | Toggle word wrap |
| `Esc` | Close palette / cancel dialog |

## Welcome screen

| Key | Action |
|-----|--------|
| `1` … `5` | Open a recent file |
| `Enter` | New empty buffer |
| Any character | Start a new buffer |
| `Ctrl+O` | Open file picker |
| `Ctrl+Q` | Quit |

## Dialogs

| Key | Action |
|-----|--------|
| `S` | Save (or Save All in the global quit dialog) |
| `D` | Discard |
| `C` / `Esc` | Cancel |
| `Y` / `N` | Overwrite / cancel when the file changed on disk |

## Vim mode (toggle with `F5`)

| Key | Action (Normal mode) |
|-----|----------------------|
| `h j k l` | Move cursor |
| `w b` | Next/previous word |
| `0 $` | Line start/end |
| `i I a A o O` | Enter insert mode |
| `x` | Delete character |
| `dd` | Delete line |
| `yy` | Copy line |
| `p P` | Paste after/before |
| `u` / `Ctrl+R` | Undo / redo |
| `:w` `:q` `:wq` `:q!` | Save / quit / save+quit / force quit |
| `Esc` | Back to Normal mode |
