package ui

import (
	"slices"
	"strings"
)

// maxHeld is how many different screens the rows of Bubble Tea can come from. A
// screen takes up to 50 KB in a large window.
const maxHeld = 8

// openRow ends a row with an open style that the next row closes. The screen
// looks the same, but Bubble Tea cannot draw such a row on its own, so it draws
// every row.
const openRow = "\x1b[1m\n\x1b[m"

// trail tracks which earlier screens Bubble Tea keeps in memory. Bubble Tea draws
// only the rows that changed. The cells of a row are parts of the text of the
// screen that drew the row. So they keep all of that text in memory, and a shell
// that fills its window row by row can keep one screen for each row.
type trail struct {
	rows []string // the last screen
	from []int    // the number of the screen that drew each row
	last int      // the number of the last screen
}

// limit returns the text of the next screen. When the rows come from more than
// maxHeld screens, the text makes Bubble Tea draw every row, which frees the
// earlier screens.
func (t *trail) limit(screen string) string {
	t.draw(screen)

	if n := len(slices.Compact(slices.Sorted(slices.Values(t.from)))); n <= maxHeld {
		return screen
	}

	screen = strings.Replace(screen, "\n", openRow, 1)
	t.rows = nil
	t.draw(screen)

	return screen
}

// draw records which rows of a screen Bubble Tea draws.
func (t *trail) draw(screen string) {
	rows := strings.Split(screen, "\n")
	t.last++

	if len(rows) != len(t.rows) {
		t.rows, t.from = nil, make([]int, len(rows))
	}

	for y, row := range rows {
		if y >= len(t.rows) || row != t.rows[y] {
			t.from[y] = t.last
		}
	}

	t.rows = rows
}
