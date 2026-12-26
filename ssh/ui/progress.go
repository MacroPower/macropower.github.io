package ui

import (
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// progressTerminals holds the first version of each terminal that reads the
// progress sequence, OSC 9;4. The names are those of the replies to XTVERSION.
//
// Other terminals do not get the sequence, because some of them show a desktop
// notification for every OSC 9. Bubble Tea ends the sequence with BEL, and
// VTE ignores it with that end. So the list does not hold VTE, which GNOME
// Terminal and Ptyxis use.
var progressTerminals = map[string][]int{
	"Konsole":  {26, 4},
	"WezTerm":  {20250210},
	"ghostty":  {1, 2},
	"iTerm2":   {3, 6, 6},
	"kitty":    {0, 39},
	"mintty":   {3, 4, 2},
	"tmux":     {3, 7}, // which forwards it only to a terminal that supports it
	"xterm.js": {6},    // in VS Code
}

// readsProgress reports whether the terminal of an XTVERSION reply, such as
// "ghostty 1.2.0" or "kitty(0.39.0)", reads the progress sequence.
func readsProgress(reply string) bool { return atLeast(progressTerminals, reply) }

// atLeast reports whether terminals holds the terminal of an XTVERSION reply in
// the version of the reply or in an earlier one.
func atLeast(terminals map[string][]int, reply string) bool {
	at := strings.IndexAny(reply, " (")
	if at < 0 {
		return false
	}

	least, ok := terminals[reply[:at]]
	if !ok {
		return false
	}

	var version []int

	for part := range strings.FieldsFuncSeq(reply[at:], func(r rune) bool { return r < '0' || r > '9' }) {
		n, err := strconv.Atoi(part)
		if err != nil {
			return false
		}

		version = append(version, n)
		if len(version) == len(least) {
			break
		}
	}

	return slices.Compare(version, least) >= 0
}

// progressBar is how far the visitor is in the open text, for the tab or the
// taskbar of the terminal. It is nil, which clears the bar, when no text that
// scrolls is open. A screen on top of the text, such as the help, does not
// close it.
func (m *model) progressBar() *tea.ProgressBar {
	if !m.progress {
		return nil
	}

	for _, s := range slices.Backward(m.stack) {
		if r, ok := s.(*reader); ok && r.progress() > 0 {
			return tea.NewProgressBar(tea.ProgressBarDefault, int(100*r.progress()))
		}
	}

	return nil
}
