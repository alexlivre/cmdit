package ui

import (
	"unicode"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/alexb/cmdit/internal/opentui"
)

// inputToKeyName returns a canonical key string (e.g. "ctrl+s", "alt+up", "ctrl+b")
// and a matching tea.KeyMsg for OpenTUI key events.
func translateKey(ev opentui.InputEvent) (string, tea.KeyMsg, bool) {
	if ev.Action == opentui.InputKeyRelease {
		return "", tea.KeyMsg{}, false
	}

	ctrl := ev.Modifiers&opentui.ModCtrl != 0
	alt := ev.Modifiers&opentui.ModAlt != 0
	shift := ev.Modifiers&opentui.ModShift != 0

	// Special functional / control keys
	switch ev.Code {
	case opentui.KeyEscape:
		return "esc", tea.KeyMsg{Type: tea.KeyEsc}, true
	case opentui.KeyEnter, opentui.KeyKPEnter:
		if alt {
			return "alt+enter", tea.KeyMsg{Type: tea.KeyEnter, Alt: true}, true
		}
		return "enter", tea.KeyMsg{Type: tea.KeyEnter}, true
	case opentui.KeyTab:
		if shift {
			return "shift+tab", tea.KeyMsg{Type: tea.KeyShiftTab}, true
		}
		return "tab", tea.KeyMsg{Type: tea.KeyTab}, true
	case opentui.KeyBackspace:
		if ctrl {
			return "ctrl+backspace", tea.KeyMsg{Type: tea.KeyCtrlW}, true
		}
		if alt {
			return "alt+backspace", tea.KeyMsg{Type: tea.KeyBackspace, Alt: true}, true
		}
		return "backspace", tea.KeyMsg{Type: tea.KeyBackspace}, true
	case opentui.KeyDelete:
		return "delete", tea.KeyMsg{Type: tea.KeyDelete}, true
	case opentui.KeyInsert:
		return "insert", tea.KeyMsg{Type: tea.KeyInsert}, true
	case opentui.KeyUp:
		if alt {
			return "alt+up", tea.KeyMsg{Type: tea.KeyUp, Alt: true}, true
		}
		if ctrl {
			return "ctrl+up", tea.KeyMsg{Type: tea.KeyCtrlUp}, true
		}
		return "up", tea.KeyMsg{Type: tea.KeyUp}, true
	case opentui.KeyDown:
		if alt {
			return "alt+down", tea.KeyMsg{Type: tea.KeyDown, Alt: true}, true
		}
		if ctrl {
			return "ctrl+down", tea.KeyMsg{Type: tea.KeyCtrlDown}, true
		}
		return "down", tea.KeyMsg{Type: tea.KeyDown}, true
	case opentui.KeyLeft:
		if ctrl {
			return "ctrl+left", tea.KeyMsg{Type: tea.KeyCtrlLeft}, true
		}
		if alt {
			return "alt+left", tea.KeyMsg{Type: tea.KeyLeft, Alt: true}, true
		}
		return "left", tea.KeyMsg{Type: tea.KeyLeft}, true
	case opentui.KeyRight:
		if ctrl {
			return "ctrl+right", tea.KeyMsg{Type: tea.KeyCtrlRight}, true
		}
		if alt {
			return "alt+right", tea.KeyMsg{Type: tea.KeyRight, Alt: true}, true
		}
		return "right", tea.KeyMsg{Type: tea.KeyRight}, true
	case opentui.KeyHome:
		if ctrl {
			return "ctrl+home", tea.KeyMsg{Type: tea.KeyCtrlHome}, true
		}
		return "home", tea.KeyMsg{Type: tea.KeyHome}, true
	case opentui.KeyEnd:
		if ctrl {
			return "ctrl+end", tea.KeyMsg{Type: tea.KeyCtrlEnd}, true
		}
		return "end", tea.KeyMsg{Type: tea.KeyEnd}, true
	case opentui.KeyPageUp:
		return "pgup", tea.KeyMsg{Type: tea.KeyPgUp}, true
	case opentui.KeyPageDown:
		return "pgdown", tea.KeyMsg{Type: tea.KeyPgDown}, true
	case opentui.KeyF1:
		return "f1", tea.KeyMsg{Type: tea.KeyF1}, true
	case opentui.KeyF2:
		return "f2", tea.KeyMsg{Type: tea.KeyF2}, true
	case opentui.KeyF3:
		return "f3", tea.KeyMsg{Type: tea.KeyF3}, true
	case opentui.KeyF4:
		return "f4", tea.KeyMsg{Type: tea.KeyF4}, true
	case opentui.KeyF5:
		return "f5", tea.KeyMsg{Type: tea.KeyF5}, true
	case opentui.KeyF6:
		return "f6", tea.KeyMsg{Type: tea.KeyF6}, true
	case opentui.KeyF7:
		return "f7", tea.KeyMsg{Type: tea.KeyF7}, true
	case opentui.KeyF8:
		return "f8", tea.KeyMsg{Type: tea.KeyF8}, true
	case opentui.KeyF9:
		return "f9", tea.KeyMsg{Type: tea.KeyF9}, true
	case opentui.KeyF10:
		return "f10", tea.KeyMsg{Type: tea.KeyF10}, true
	case opentui.KeyF11:
		return "f11", tea.KeyMsg{Type: tea.KeyF11}, true
	case opentui.KeyF12:
		return "f12", tea.KeyMsg{Type: tea.KeyF12}, true
	}

	// Ctrl+<key>
	if ctrl && !alt {
		ch := rune(ev.Code)
		if ev.BaseCode != 0 {
			ch = rune(ev.BaseCode)
		}
		if ch >= 'A' && ch <= 'Z' {
			ch = unicode.ToLower(ch)
		}
		if ch >= 'a' && ch <= 'z' {
			if shift {
				return "ctrl+shift+" + string(ch), tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{unicode.ToUpper(ch)}}, true
			}
			t := tea.KeyType(int(tea.KeyCtrlA) + int(ch-'a'))
			return "ctrl+" + string(ch), tea.KeyMsg{Type: t}, true
		}
		switch ch {
		case '\\':
			return "ctrl+\\", tea.KeyMsg{Type: tea.KeyCtrlBackslash}, true
		case '/':
			return "ctrl+/", tea.KeyMsg{Type: tea.KeyCtrlUnderscore}, true
		case '1', '2', '3', '4', '5', '6', '7', '8', '9':
			return "ctrl+" + string(ch), tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{ch}}, true
		}
	}

	// Alt+<key>
	if alt && !ctrl {
		ch := rune(ev.Code)
		if ev.BaseCode != 0 {
			ch = rune(ev.BaseCode)
		}
		if ch >= 32 && ch < 127 {
			lower := unicode.ToLower(ch)
			if shift {
				return "shift+alt+" + string(lower), tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{ch}, Alt: true}, true
			}
			return "alt+" + string(lower), tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{lower}, Alt: true}, true
		}
	}

	// Printable text (including UTF-8 / IME output)
	if ev.Text != "" {
		runes := []rune(ev.Text)
		if len(runes) == 1 && runes[0] == ' ' {
			return " ", tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}}, true
		}
		return ev.Text, tea.KeyMsg{Type: tea.KeyRunes, Runes: runes}, true
	}

	if ev.Code >= 32 && ev.Code != 127 {
		r := rune(ev.Code)
		if r == ' ' {
			return " ", tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}}, true
		}
		return string(r), tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}, true
	}

	return "", tea.KeyMsg{}, false
}
