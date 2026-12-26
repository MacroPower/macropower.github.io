package ui

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// row builds one line of a panel from text at fixed columns.
type row struct {
	styled, plain strings.Builder
	gauges        []gauge
	x             int
}

// gauge is a bar in a row that shows a number or a time. It keeps its color
// under the cursor.
type gauge struct {
	st   lipgloss.Style
	x, w int
}

// put writes s at column x. Text that is already past x moves s to the right.
func (r *row) put(x int, st lipgloss.Style, s string) {
	gap := blanks(x - r.x)
	r.plain.WriteString(gap + s)
	r.styled.WriteString(gap + st.Render(s))

	r.x += len(gap) + width(s)
}

// gauge draws a gauge of n columns at column x.
func (r *row) gauge(x int, st lipgloss.Style, n int) {
	r.put(x, st, strings.Repeat(block, n))

	r.gauges = append(r.gauges, gauge{x: r.x - n, w: n, st: st})
}

// right writes s so that it ends in column x.
func (r *row) right(x int, st lipgloss.Style, s string) { r.put(x+1-width(s), st, s) }

// render fills the row to w columns. The cursor covers all of it but the gauges.
func (r *row) render(w int, cursor bool) string {
	if !cursor {
		return pad(r.styled.String(), w)
	}

	plain, out, x := pad(r.plain.String(), w), "", 0
	for _, g := range r.gauges {
		out += sCursor.Render(ansi.Cut(plain, x, g.x)) + g.st.Render(ansi.Cut(plain, g.x, g.x+g.w))
		x = g.x + g.w
	}

	return out + sCursor.Render(ansi.Cut(plain, x, w))
}

// title names a panel, as in posts(all)[7] </homelab>.
type title struct {
	kind   string
	scope  string
	filter string
	count  int // -1 shows none
}

func (t title) render(w int) string {
	count, filter := "", ""
	if t.count >= 0 {
		count = sTitle.Render("[") + sStrong.Render(strconv.Itoa(t.count)) + sTitle.Render("]")
	}

	if t.filter != "" {
		q := cut("/"+t.filter, max(8, w/3))
		filter = sStrong.Render(" <") + sFilter.Render(q) + sStrong.Render(">")
	}

	scope := ""
	if t.scope != "" {
		room := w - width(t.kind) - 2 - width(count) - width(filter)
		scope = sTitle.Render("(") + sScope.Render(cut(t.scope, max(1, room))) + sTitle.Render(")")
	}

	return cut(sTitle.Render(t.kind)+scope+count+filter, w)
}

// frame is a box around the lines of a panel.
type frame struct {
	title   *title
	note    string  // on the bottom edge, at the right
	read    float64 // the part of the bottom edge to mark, from 0 to 1
	w, h    int
	focused bool
}

// draw puts lines in the frame, and cuts or fills them to its size.
func (f frame) draw(lines []string) []string {
	st := sIdle
	if f.focused {
		st = sFocus
	}

	in := f.w - 2
	out := make([]string, 0, f.h)

	top := strings.Repeat("─", in)
	if f.title != nil {
		t := " " + f.title.render(in-4) + " "
		left := (f.w-width(t))/2 - 1
		top = strings.Repeat("─", left)
		out = append(out, st.Render("┌"+top)+t+st.Render(strings.Repeat("─", in-left-width(t))+"┐"))
	} else {
		out = append(out, st.Render("┌"+top+"┐"))
	}

	for i := range f.h - 2 {
		l := ""
		if i < len(lines) {
			l = lines[i]
		}

		out = append(out, st.Render("│")+pad(l, in)+st.Render("│"))
	}

	edge := func(from, to int) string { // the columns from (inclusive) to (exclusive) of the bottom edge
		done := min(max(int(f.read*float64(in)), from), to)

		return sDone.Render(strings.Repeat("━", done-from)) + st.Render(strings.Repeat("─", to-done))
	}

	bottom := edge(0, in)
	if n := width(f.note); n > 0 && n+4 <= in {
		at := in - 4 - n
		bottom = edge(0, at) + sText.Render(" "+f.note+" ") + edge(in-2, in)
	}

	return append(out, st.Render("└")+bottom+st.Render("┘"))
}

// beside puts the lines of b to the right of the lines of a.
func beside(a, b []string) []string {
	out := make([]string, len(a))
	for i := range a {
		out[i] = a[i] + b[i]
	}

	return out
}

// scrollTo returns the first row to show so that row cur is among the shown
// rows of n.
func scrollTo(top, cur, shown, n int) int {
	return max(0, min(max(top, cur-shown+1), cur, n-shown))
}

// position says which rows of n show, or nothing when all of them do.
func position(top, shown, n int) string {
	if shown >= n {
		return ""
	}

	return fmt.Sprintf("%d-%d of %d", top+1, top+shown, n)
}
