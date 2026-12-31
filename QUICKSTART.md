# cmdit Quickstart — 5 minutes to master

## Install

**Windows (PowerShell):**
```
irm https://raw.githubusercontent.com/alexlivre/cmdit/main/install.ps1 | iex
```

**Linux / macOS:**
```bash
curl -fsSL https://raw.githubusercontent.com/alexlivre/cmdit/main/install.sh | bash
```

Verify the binary and OpenTUI native runtime:
```bash
cmdit --check-runtime
```

## Open a file

```bash
cmdit myfile.txt             # Opens existing or creates new
cmdit +42 main.go README.md  # Open multiple tabs, jump to line 42
cmdit                        # Welcome screen with recent files
```

## Start typing

No modes. No `:wq`. No `hjkl`. Just type like Notepad.

| Action | Shortcut |
|--------|----------|
| Save | `Ctrl+S` |
| Quit | `Ctrl+Q` |
| Undo | `Ctrl+Z` |
| Redo | `Ctrl+Y` |
| Copy | `Ctrl+C` |
| Cut | `Ctrl+X` |
| Paste | `Ctrl+V` |

## What you need for the first 5 minutes

1. **Open** a file: `cmdit hello.txt`
2. **Type** something
3. **Save**: `Ctrl+S`
4. **Quit**: `Ctrl+Q`

That's it. You're done.

## When you want more

| Feature | How |
|---------|-----|
| See all commands | `Ctrl+P` |
| File explorer sidebar | `Ctrl+B` |
| Shortcuts help overlay | `F1` |
| Search | `Ctrl+F` |
| Replace / Replace All | `Ctrl+H` / `Alt+A` |
| Open another file | `Ctrl+O` |
| Duplicate / delete line | `Ctrl+Shift+D` / `Ctrl+Shift+K` |
| Move line up / down | `Alt+Up` / `Alt+Down` |
| Toggle line comment | `Ctrl+/` |
| New tab | `Ctrl+T` |
| Switch tab | `F8` next / `F7` prev |
| Close tab | `Ctrl+W` |
| Split screen | `Ctrl+\` |
| Cycle 7 truecolor themes | `F6` |
| Vim mode | `F5` |
| Word wrap | `Alt+Z` |
| Rename file | `F2` |
| Save as... | `F3` |
| Toggle auto-save | `F9` |

Config is stored at `$XDG_CONFIG_HOME/cmdit/config.json` (Linux) or `%APPDATA%\cmdit\config.json` (Windows), with legacy fallback to `~/.cmdit/config.json`.

---

Full shortcuts: [CHEATSHEET.md](CHEATSHEET.md)
