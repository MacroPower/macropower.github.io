package ui

import (
	"slices"

	"github.com/charmbracelet/x/ansi"

	tea "charm.land/bubbletea/v2"
)

// dialogMeasure is the widest line of text in a [dialog].
const dialogMeasure = 60

// dialog is a screen that shows a box on top of the screen below it.
type dialog struct {
	// Text renders the lines above the keys at a width.
	text func(w int) []string

	// Confirm runs on enter. When it is nil, enter closes the dialog.
	confirm func(*model) tea.Cmd

	title title
	keys  []hint
	w, h  int // the body
}

func (d *dialog) crumb() string { return d.title.kind }

func (d *dialog) view() string { return "" }

func (d *dialog) resource() *resource { return nil }

func (d *dialog) hints() []hint { return d.keys }

func (d *dialog) layout(w, h, _ int) { d.w, d.h = w, h }

func (d *dialog) key(m *model, k string) (tea.Cmd, bool) {
	switch {
	case k != "enter":
		return nil, false
	case d.confirm != nil:
		return d.confirm(m), true
	default:
		return m.back(), true
	}
}

func (d *dialog) wheel(*model, int, int, int) {}

func (d *dialog) draw(m *model, y int) []string {
	const edge, inset = 2, 2 // the frame, and the blank columns on each side

	// The screen below does not get clicks.
	n := len(m.areas)
	out := m.stack[len(m.stack)-2].draw(m, y)
	m.areas = m.areas[:n]

	text := d.text(min(dialogMeasure, d.w-2*edge-2*inset))

	keys := &row{}
	starts := make([]int, len(d.keys))

	for i, h := range d.keys {
		if i > 0 {
			starts[i] = keys.x + 3
		}

		keys.put(starts[i], sKey, "<"+h.show+">")
		keys.put(keys.x+1, sText, h.what)
	}

	longest := keys.x
	for _, l := range text {
		longest = max(longest, width(l))
	}

	// A blank line sits before the text, and another one between the text and
	// the keys. The keys show even when the text does not fit.
	text = text[:min(len(text), max(0, d.h-edge-3))]
	lines := slices.Concat([]string{""}, text, []string{"", keys.styled.String()})

	for i := range lines {
		lines[i] = blanks(inset) + lines[i]
	}

	f := frame{
		title: &d.title, h: len(lines) + edge, focused: m.focused(d),
		w: min(max(longest, width(d.title.render(dialogMeasure))+2)+edge+2*inset, d.w-edge),
	}
	x, top := (d.w-f.w)/2, (d.h-f.h)/2

	for i, h := range d.keys {
		m.click(x+1+inset+starts[i], y+top+len(lines), h.width(), 1, m.press(h))
	}

	for i, l := range f.draw(lines) {
		out[top+i] = over(out[top+i], l, x)
	}

	return out
}

// over returns the line below with the line above on top of it, from column x.
func over(below, above string, x int) string {
	from, to := x+width(above), width(below)

	// A character of two columns can lie across an edge. Blanks replace it.
	right := ansi.Cut(below, from, to)
	if width(right) > to-from {
		right = ansi.Cut(below, from+1, to)
	}

	return pad(ansi.Cut(below, 0, x), x) + above + blanks(to-from-width(right)) + right
}
