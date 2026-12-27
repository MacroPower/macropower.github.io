package ui

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

// table is a screen with rows to select. For the content of the site, a second
// panel previews the resource in the selected row.
type table struct {
	// Open runs on enter in place of [model.show].
	open func(*model, record) tea.Cmd

	kind   string // the breadcrumb and the first word of the title
	scope  string // the word in parentheses in the title
	verb   string // what enter does
	noun   [2]string
	filter string
	cols   []column
	rows   []record

	cursor, top int
	w, h        int
	brief       int // the height of the preview that shows any row in full, or 0
	sortCol     int // -1 keeps the original order
	desc        bool
}

type column struct {
	title string
	right bool
	age   bool // shift-a sorts by this column
	url   bool
	wide  int // the width when the window has room for it
	least int // the narrowest useful width, for a column that can shrink
	drop  int // columns with higher numbers leave first, and 0 never leaves
}

// Columns with this drop number or a higher one show only when every other
// column has its full width.
const extra = 3

type cell struct {
	text string
	num  float64
	void bool // sorts last in both directions
}

// record is one row. Rows that do not stand for a resource have a nil
// resource, and index tells them apart.
type record struct {
	res   *resource
	hay   string // the lower case text that the filter searches
	cells []cell
	index int
}

func word(s string) cell { return cell{text: s, void: s == "" || s == none} }

func number(n int) cell { return cell{text: strconv.Itoa(n), num: float64(n)} }

// since shows an age, so the most recent date sorts first.
func since(t, now time.Time) cell { return cell{text: age(t, now), num: -float64(t.Unix())} }

// month shows a date. It sorts like [since].
func month(t time.Time) cell {
	if t.IsZero() {
		return cell{text: "-", void: true}
	}

	return cell{text: t.Format("Jan 2006"), num: -float64(t.Unix())}
}

func (t *table) add(res *resource, cells ...cell) {
	var hay []string

	if res != nil {
		hay = append(hay, res.title, res.about)
		hay = append(hay, res.sub...)
		hay = append(hay, res.notes...)
	}

	for _, c := range cells {
		hay = append(hay, c.text)
	}

	t.rows = append(t.rows, record{
		res: res, index: len(t.rows), cells: cells, hay: strings.ToLower(strings.Join(hay, " ")),
	})
}

// visible is the filtered and sorted list of rows. A filter that starts with
// "!" keeps the rows that do not match, as in k9s.
func (t *table) visible() []record {
	var out []record

	q, not := strings.CutPrefix(strings.ToLower(strings.TrimSpace(t.filter)), "!")
	for _, r := range t.rows {
		if q == "" || strings.Contains(r.hay, q) != not {
			out = append(out, r)
		}
	}

	if t.sortCol < 0 {
		return out
	}

	slices.SortStableFunc(out, func(a, b record) int {
		x, y := a.cells[t.sortCol], b.cells[t.sortCol]
		if x.void != y.void {
			if x.void {
				return 1
			}

			return -1
		}

		c := cmp.Or(cmp.Compare(x.num, y.num), strings.Compare(strings.ToLower(x.text), strings.ToLower(y.text)))
		if t.desc {
			return -c
		}

		return c
	})

	return out
}

func (t *table) selected() (record, bool) {
	rows := t.visible()
	if len(rows) == 0 {
		return record{}, false
	}

	t.cursor = min(max(t.cursor, 0), len(rows)-1)

	return rows[t.cursor], true
}

func (t *table) move(by int) { t.cursor = max(0, min(t.cursor+by, len(t.visible())-1)) }

// sortKey sorts by the shown column with a title that starts with the letter
// key, or by age for "A". A repeat reverses the order, and the next one moves
// to the next column with that letter.
func (t *table) sortKey(key string) bool {
	var found []int

	ps := t.places(t.w - 6)
	for i, c := range t.cols {
		if key == "A" && c.age {
			found = []int{i}

			break
		}

		if ps[i].w > 0 && c.title[:1] == key {
			found = append(found, i)
		}
	}

	if len(found) == 0 {
		return false
	}

	at := slices.Index(found, t.sortCol)
	if at < 0 || t.desc != t.cols[t.sortCol].startsDesc() {
		at = (at + 1) % len(found)
	}

	t.sortBy(found[at])

	return true
}

// startsDesc reports whether the first sort by the column puts the largest
// value first.
func (c column) startsDesc() bool { return c.right && !c.age }

// sortBy sorts by column i. A repeat reverses the order.
func (t *table) sortBy(i int) {
	t.keepRow(func() {
		if t.sortCol == i {
			t.desc = !t.desc
		} else {
			t.sortCol, t.desc = i, t.cols[i].startsDesc()
		}
	})
}

// keepRow changes the order or the filter, and moves the cursor with its row.
func (t *table) keepRow(change func()) {
	sel, ok := t.selected()

	change()

	if ok {
		t.cursor = max(0, slices.IndexFunc(t.visible(), func(r record) bool { return r.index == sel.index }))
	}
}

// place is where a column starts and how wide it is. A width of 0 hides it.
type place struct{ x, w int }

// places picks the columns that fit in w columns of text. A wide window keeps
// each column at its own width, so that the eye can follow a row.
func (t *table) places(w int) []place {
	full := make([]int, len(t.cols)) // the width that shows every cell
	show := make([]bool, len(t.cols))

	for i, c := range t.cols {
		show[i] = true
		full[i] = width(c.title)

		for _, r := range t.rows {
			full[i] = max(full[i], width(r.cells[i].text))
		}
	}

	least := func(i int) int {
		if l := t.cols[i].least; l > 0 {
			return min(l, full[i])
		}

		return full[i]
	}
	total := func(gap int, size func(int) int) int {
		n := -gap
		for i := range t.cols {
			if show[i] {
				n += size(i) + gap
			}
		}

		return n
	}
	// Hide removes the shown column that has the highest drop number, when
	// that number is at least low.
	hide := func(low int) bool {
		worst := -1
		for i, c := range t.cols {
			if show[i] && c.drop >= low && (worst < 0 || c.drop > t.cols[worst].drop) {
				worst = i
			}
		}

		if worst >= 0 {
			show[worst] = false
		}

		return worst >= 0
	}
	roomy := func(i int) int {
		if t.cols[i].drop >= extra {
			return least(i)
		}

		return max(full[i], t.cols[i].wide)
	}

	gap, size := 3, roomy
	for total(gap, size) > w {
		if hide(extra) {
			continue
		}

		if gap == 3 {
			gap, size = 2, func(i int) int { return full[i] }
		} else if !hide(2) && (total(gap, least) <= w || !hide(1)) {
			break
		}
	}

	out := make([]place, len(t.cols))
	x, left := 0, w-total(gap, size)

	for i := range t.cols {
		if show[i] {
			out[i].w = size(i)
		}
	}

	// The columns on the right shrink first, and the first one shrinks past
	// its least width when nothing else is left.
	for i := range slices.Backward(t.cols) {
		if out[i].w > 0 && left < 0 {
			n := max(least(i), out[i].w+left)
			left += out[i].w - n
			out[i].w = n
		}
	}

	out[0].w = max(1, out[0].w+min(0, left))

	for i := range t.cols {
		if out[i].w == 0 {
			continue
		}

		if n := min(full[i], out[i].w+max(0, left)); t.cols[i].least > 0 && n > out[i].w {
			left -= n - out[i].w
			out[i].w = n
		}

		out[i].x = x
		x += out[i].w + gap
	}

	return out
}

func (t *table) header(ps []place) *row {
	r := &row{}
	for i, c := range t.cols {
		if ps[i].w == 0 {
			continue
		}

		if c.right {
			r.right(1+ps[i].x+ps[i].w-1, sStrong, c.title)
		} else {
			r.put(1+ps[i].x, sStrong, c.title)
		}

		if t.sortCol == i {
			r.put(r.x, sSort, arrow(t.desc))
		}
	}

	return r
}

func arrow(desc bool) string {
	if desc {
		return "↓"
	}

	return "↑"
}

func (t *table) line(rec record, ps []place) *row {
	r := &row{}
	for i, c := range t.cols {
		if ps[i].w == 0 {
			continue
		}

		st := sRow

		switch {
		case c.url || rec.res != nil && rec.res.done():
			st = sText
		case rec.res != nil && rec.res.bad:
			st = sError
		}

		s := cut(rec.cells[i].text, ps[i].w)
		if c.right {
			r.right(1+ps[i].x+ps[i].w-1, st, s)
		} else {
			r.put(1+ps[i].x, st, s)
		}
	}

	return r
}

// The table draws its header, its rows, and its frame.
const tableEdge = 3

// split divides the height between the rows and the preview. A preview of 0
// rows does not show, and rows that do not fit take what no preview needs.
func (t *table) split() (int, int) {
	n := len(t.visible())
	if n == 0 || !t.previews() || t.h < 12 {
		return t.h, 0
	}

	least := min(max(t.h/3, 5), 9)
	if t.brief > 0 {
		least = min(least, t.brief)
	}

	h := min(n+tableEdge, t.h-least)

	return h, t.h - h
}

// ofResources reports whether the rows are resources.
func (t *table) ofResources() bool { return len(t.rows) > 0 && t.rows[0].res != nil }

// previews reports whether the table can show a preview. As in k9s, the tables
// of the [cluster] have none, and describe shows what their columns do not.
func (t *table) previews() bool { return t.ofResources() && !t.rows[0].res.simulated() }

func (t *table) crumb() string { return t.kind }

func (t *table) view() string {
	if slices.Contains(views[:], t.kind) {
		return t.kind
	}

	return ""
}

func (t *table) resource() *resource {
	r, _ := t.selected()

	return r.res
}

func (t *table) layout(w, h, _ int) {
	if w != t.w && t.previews() {
		t.brief = 0
		for _, r := range t.rows {
			if n := previewHeight(r.res, w-4); n > 0 {
				t.brief = max(t.brief, n+2)
			} else {
				t.brief = 0

				break
			}
		}
	}

	t.w, t.h = w, h
}

func (t *table) begin() {}

func (t *table) search(q string) {
	switch q {
	case t.filter:
	case "":
		t.keepRow(func() { t.filter = "" })
	default:
		t.filter, t.cursor = q, 0
	}
}

func (t *table) query() string { return t.filter }

func (t *table) hints() []hint {
	var hs []hint

	r, found := t.selected()
	if found {
		hs = append(hs, hint{show: "enter", what: t.verb, rank: 1})
	}

	if found && t.ofResources() {
		if t.verb != describeVerb {
			hs = append(hs, hint{show: "d", what: describeVerb, rank: 6})
		}

		hs = append(hs, hint{show: "y", what: "YAML", rank: 7})
		if t.verb != copyVerb && r.res.url != "" {
			hs = append(hs, hint{show: "c", what: copyVerb, rank: 8})
		}

		if r.res.other != nil {
			hs = append(hs, decodeHint(r.res))
		}

		// A visitor can delete only pods, and only pods can have a shell.
		if r.res.kind == podKind {
			hs = append(
				hs,
				hint{show: "s", what: "Shell", rank: 5},
				hint{show: "ctrl-k", key: "ctrl+k", what: "Delete", rank: 5},
			)
		}
	}

	hs = append(
		hs,
		hint{show: "/", what: "Filter", rank: 2},
		hint{show: "esc", what: "Back", rank: 3},
		hint{show: ":", what: "Command", rank: 4},
	)
	if slices.ContainsFunc(t.cols, func(c column) bool { return c.title == "NAME" }) {
		hs = append(hs, hint{show: "shift-n", key: "N", what: "Sort name", rank: 11})
	}

	if slices.ContainsFunc(t.cols, func(c column) bool { return c.age }) {
		hs = append(hs, hint{show: "shift-a", key: "A", what: "Sort age", rank: 12})
	}

	if t.kind != "aliases" {
		hs = append(hs, hintAliases)
	}

	return append(hs, hintHelp, hintQuit)
}

func (t *table) key(m *model, k string) (tea.Cmd, bool) {
	rows, _ := t.split()
	page := max(1, rows-tableEdge-1)

	switch k {
	case "down", "j":
		t.move(1)
	case "up", "k":
		t.move(-1)
	case "pgdown", "space", "ctrl+f":
		t.move(page)
	case "pgup", "b", "ctrl+b":
		t.move(-page)
	case "ctrl+d":
		t.move(max(1, page/2))
	case "ctrl+u":
		t.move(-max(1, page/2))
	case "home", "g":
		t.cursor = 0
	case "end", "G":
		t.move(len(t.rows))
	case "enter", "right", "l":
		return t.enter(m), true
	case "s":
		r, ok := t.selected()
		if !ok || t.kind != podsView {
			return nil, false
		}

		m.openShell(r.res)

	default:
		return nil, t.sortKey(k)
	}

	return nil, true
}

func (t *table) enter(m *model) tea.Cmd {
	r, ok := t.selected()

	switch {
	case !ok:
		return nil
	case t.open != nil:
		return t.open(m, r)
	default:
		return m.show(r.res)
	}
}

func (t *table) wheel(_ *model, _, _, by int) { t.move(by) }

func (t *table) draw(m *model, y int) []string {
	rows := t.visible()
	h, rest := t.split()
	f := frame{
		title: &title{kind: t.kind, scope: t.scope, count: len(rows), filter: t.filter},
		w:     t.w, h: h, focused: m.focused(t),
	}

	ps := t.places(t.w - 6)
	lines := []string{t.header(ps).render(t.w-2, false)}

	for i, p := range ps {
		if p.w > 0 {
			m.click(2+p.x, y+1, p.w, 1, func() tea.Cmd {
				t.sortBy(i)

				return nil
			})
		}
	}

	if len(rows) == 0 {
		lines = append(
			lines,
			" "+sText.Render("Nothing matches this filter."),
			" "+sText.Render("Press esc to clear it."),
		)

		return f.draw(lines)
	}

	sel, _ := t.selected()
	n := min(len(rows), h-tableEdge)
	t.top = scrollTo(t.top, t.cursor, n, len(rows))
	f.note = position(t.top, n, len(rows))

	for i := t.top; i < t.top+n; i++ {
		m.click(1, y+1+len(lines), t.w-2, 1, func() tea.Cmd {
			if t.cursor == i {
				return t.enter(m)
			}

			t.cursor = i

			return nil
		})

		lines = append(lines, t.line(rows[i], ps).render(t.w-2, i == t.cursor))
	}

	out := f.draw(lines)
	if rest == 0 {
		return out
	}

	p := frame{title: &title{kind: "preview", scope: sel.res.name, count: -1}, w: t.w, h: rest}

	return append(out, p.draw(preview(sel.res, t.w-4, rest-2))...)
}
