package editor

// autoClosePairs maps opening characters to their closing counterparts.
var autoClosePairs = map[rune]rune{
	'(':  ')',
	'[':  ']',
	'{':  '}',
	'"':  '"',
	'\'': '\'',
	'`':  '`',
}

// shouldAutoClose returns (closingRune, true) if the character should trigger auto-close.
func shouldAutoClose(r rune) (rune, bool) {
	closer, ok := autoClosePairs[r]
	return closer, ok
}

// markAutoClosed records that position 'pos' has an auto-closed pair.
func (m *Model) markAutoClosed(pos int) {
	if m.autoClosed == nil {
		m.autoClosed = make(map[int]bool)
	}
	m.autoClosed[pos] = true
}

// isAutoClosed checks if the character at position 'pos' was auto-closed.
func (m *Model) isAutoClosed(pos int) bool {
	if m.autoClosed == nil {
		return false
	}
	return m.autoClosed[pos]
}
