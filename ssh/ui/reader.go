package ui

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"

	tea "charm.land/bubbletea/v2"

	"github.com/MacroPower/macropower.github.io/ssh/markdown"
)

const (
	// Measure is the widest line of text to read.
	measure = 76

	// Widest is the widest line of a diagram.
	widest = 120
)

// The list of sections sits this many columns after the text, and shows when
// it gets at least asideMin columns.
const (
	asideGap = 5
	asideMin = 24
	asideMax = 60
)

type readerKind string

const (
	readKind     readerKind = "read" // a post or the CV
	describeKind readerKind = "describe"
	yamlKind     readerKind = "yaml"
	logsKind     readerKind = "logs" // of a pod
	helpKind     readerKind = "help"
)

// reader is a screen with text that scrolls.
type reader struct {
	kind  readerKind
	title title
	name  string    // the breadcrumb
	res   *resource // nil for help

	// Labels are the short forms of headings, for the list beside the text.
	labels map[string]string

	// Build renders the text at a width. A diagram can use up to room columns.
	build func(width, room int) page
	page  page
	sharp map[int]bool // the pictures of page that the terminal shows in full, see [model.sharpen]

	filter string
	marks  map[int][]lipgloss.Range // the matches in each line
	found  []int                    // lines where a match of filter starts
	at     int                      // index in found
	anchor int                      // the top line when the search began

	// The section last jumped to counts as current until the text scrolls,
	// because a short section near the end cannot reach the top line.
	jumped  int // from 1, and 0 is none
	jumpTop int

	w, h        int // the frame
	inset       int // columns between the edge of the window and the text
	width, room int // the text
	rows        int // lines of text that show
	top         int
	tall        bool
}

// page is the text of a reader at one width.
type page struct {
	lines    []string
	heads    []markdown.Heading
	pictures []picture
	index    index
}

func newPage(lines []string, heads []markdown.Heading) page {
	return page{lines: lines, heads: heads, index: newIndex(lines)}
}

func (r *reader) crumb() string { return r.name }

func (r *reader) view() string {
	if r.res == nil {
		return ""
	}

	return r.res.view()
}

func (r *reader) resource() *resource { return r.res }

func (r *reader) layout(w, h, bar int) {
	r.w, r.h = w, h
	r.inset, r.tall = 2, false

	if r.kind == readKind {
		r.inset, r.tall = readInset(w), h+bar >= 27
	}

	r.rows = max(1, h-2)
	if r.tall {
		r.rows = max(1, h-4)
	}

	room := min(widest, w-2*r.inset)
	r.resize(min(measure, room), room)
	r.scroll(0)
}

// lead counts the rows of the frame before the first line of the text.
func (r *reader) lead() int {
	if r.tall {
		return 2
	}

	return 1
}

// readInset is the inset of a text to read in a window of w columns.
func readInset(w int) int {
	if w >= measure+6 {
		return 3
	}

	return 2
}

// windowFor is the least width of a window that shows a line of n columns, or
// 0 when no window does.
func windowFor(n int) int {
	if n > widest {
		return 0
	}

	w := n
	for w-2*readInset(w) < n {
		w++
	}

	return w
}

// resize renders the text at a new width and keeps the reader at the same
// point of the same section.
func (r *reader) resize(width, room int) {
	if width == r.width && room == r.room {
		return
	}

	if width != r.width {
		r.sharp = nil
	}

	old := r.page
	r.width, r.room = width, room
	r.page = r.build(width, room)

	if old.lines == nil {
		return
	}

	pinned := r.jumped > 0 && r.jumpTop == r.top
	r.top, r.anchor = moved(old, r.page, r.top), moved(old, r.page, r.anchor)

	if pinned {
		r.goTo(r.jumped - 1)
	} else {
		r.jumped = 0
	}

	r.match()
}

// moved finds the line of b that holds the text at line of a.
func moved(a, b page, line int) int {
	i := sectionAt(a.heads, line)
	from, to := a.bounds(i)
	start, end := b.bounds(i)

	return start + (line-from)*(end-start)/(to-from)
}

// bounds are the first line of section i and the line after its last one. The
// text before the first heading is section -1.
func (p page) bounds(i int) (int, int) {
	from, to := 0, len(p.lines)
	if i >= 0 && i < len(p.heads) {
		from = p.heads[i].Line
	}

	if i+1 < len(p.heads) {
		to = p.heads[i+1].Line
	}

	return from, max(from+1, to)
}

// sectionAt is the index of the last heading at or before line, or -1.
func sectionAt(hs []markdown.Heading, line int) int {
	at := -1
	for i, h := range hs {
		if h.Line <= line {
			at = i
		}
	}

	return at
}

// section is the index of the section at the first text on the screen, or -1.
func (r *reader) section() int {
	if r.jumped > 0 && r.jumpTop == r.top {
		return r.jumped - 1
	}

	at := r.top
	for at < len(r.page.lines)-1 && plainText(r.page.lines[at]) == "" {
		at++
	}

	return sectionAt(r.page.heads, at)
}

func (r *reader) goTo(i int) {
	if i < 0 || i >= len(r.page.heads) {
		return
	}

	r.top = min(r.page.heads[i].Line, r.limit())
	r.jumped, r.jumpTop = i+1, r.top
}

// jump moves to the next section, or to the start of the current one and then
// to its predecessor.
func (r *reader) jump(by int) {
	i := r.section()

	switch {
	case by > 0:
		r.goTo(i + 1)
	case i >= 0 && r.top > r.page.heads[i].Line:
		r.goTo(i)
	case i > 0:
		r.goTo(i - 1)
	default:
		r.top = 0
	}
}

// limit is the last line that can be at the top.
func (r *reader) limit() int { return max(0, len(r.page.lines)-r.rows) }

func (r *reader) scroll(by int) { r.top = min(max(0, r.top+by), r.limit()) }

func (r *reader) begin() { r.anchor = r.top }

func (r *reader) query() string { return r.filter }

// search finds q from the line where the search began.
func (r *reader) search(q string) {
	r.filter, r.at = q, 0
	r.top = r.anchor
	r.scroll(0)
	r.match()

	for i, l := range r.found {
		if l >= r.top {
			r.at = i

			break
		}
	}

	r.showMatch()
}

func (r *reader) match() {
	r.found, r.marks = r.page.index.find(r.filter)
	r.at = min(r.at, max(0, len(r.found)-1))
}

// nextMatch moves by 1 or -1 from the current match, or from the top of the
// screen when that match does not show.
func (r *reader) nextMatch(by int) {
	n := len(r.found)
	if n == 0 {
		return
	}

	if r.shows(r.found[r.at]) {
		r.at = (r.at + by + n) % n
	} else {
		below, _ := slices.BinarySearch(r.found, r.top) // the first match from the top line on
		if by < 0 {
			below--
		}

		r.at = (below + n) % n
	}

	r.showMatch()
}

// shows reports whether line l is on the screen.
func (r *reader) shows(l int) bool { return l >= r.top && l < r.top+r.rows }

func (r *reader) showMatch() {
	if len(r.found) == 0 {
		return
	}

	if l := r.found[r.at]; !r.shows(l) {
		r.top = l
		r.scroll(-r.rows / 3)
	}
}

// hides reports whether a picture that the terminal shows in full is on line i.
// Its half blocks would only cost time then.
func (r *reader) hides(i int) bool {
	for n := range r.sharp {
		if r.page.pictures[n].covers(i) {
			return true
		}
	}

	return false
}

// line returns line i with the matches of the search marked.
func (r *reader) line(i int) string { return lipgloss.StyleRanges(r.page.lines[i], r.marks[i]...) }

func (r *reader) hints() []hint {
	search := hint{show: "/", what: "Search", rank: 5}
	back := hint{show: "esc", what: "Back", rank: 1}
	url := hint{show: "c", what: copyVerb, rank: 7}
	describe := hint{show: "d", what: describeVerb, rank: 3}
	yaml := hint{show: "y", what: "YAML", rank: 3}
	scroll := hint{show: "↑↓", key: "down", what: "Scroll", rank: 8}

	var next []hint

	if n := len(r.found); n > 1 || n == 1 && !r.shows(r.found[0]) {
		next = []hint{{show: "n", what: "Next match", rank: 2}}
	}

	var hs []hint

	switch r.kind {
	case readKind:
		if r.limit() > 0 {
			hs = append(hs, hint{show: "space", what: "Page down", rank: 3})
		}

		if len(r.page.heads) > 0 {
			hs = append(
				hs,
				hint{show: "tab", what: "Next section", rank: 4},
				hint{show: "s", what: "Sections", rank: 6},
			)
		}

		hs = append(hs, next...)

		return append(hs, search, url, back, hintHelp, hint{show: ":", what: "Command", rank: 9})

	case describeKind:
		hs = slices.Concat(next, []hint{yaml})
		if r.res.url != "" {
			hs = append(hs, url)
		}

		if r.res.other != nil {
			hs = append(hs, decodeHint(r.res))
		}

		hs = append(hs, search, back)

	case logsKind:
		hs = slices.Concat(next, []hint{describe, yaml, search, back})
	case yamlKind:
		url.what = "Copy YAML"
		if r.res.other != nil {
			// A visitor needs the copy to decode the values with other tools.
			url.rank = 3

			next = append(next, decodeHint(r.res))
		}

		hs = slices.Concat(next, []hint{describe, url, search, back})

	case helpKind:
		hs = slices.Concat(next, []hint{search, back})
	}

	if r.limit() > 0 {
		hs = append(hs, scroll)
	}

	hs = append(hs, hint{show: ":", what: "Command", rank: 4}, hintAliases)
	if r.kind != helpKind {
		hs = append(hs, hintHelp)
	}

	return append(hs, hintQuit)
}

func (r *reader) key(m *model, k string) (tea.Cmd, bool) {
	switch k {
	case "down", "j", "enter":
		r.scroll(1)
	case "up", "k":
		r.scroll(-1)
	case "space", "pgdown", "ctrl+f":
		r.scroll(max(1, r.rows-2))
	case "b", "pgup", "ctrl+b", "shift+space":
		r.scroll(-max(1, r.rows-2))
	case "ctrl+d":
		r.scroll(max(1, r.rows/2))
	case "ctrl+u":
		r.scroll(-max(1, r.rows/2))
	case "g", "home":
		r.top = 0
	case "G", "end":
		r.top = r.limit()
	case "tab", "]":
		r.jump(1)
	case "shift+tab", "[":
		r.jump(-1)
	case "n":
		r.nextMatch(1)
	case "N":
		r.nextMatch(-1)
	case "s":
		if len(r.page.heads) > 0 {
			m.push(r.sections())
		}

	default:
		return nil, false
	}

	return nil, true
}

// sections is a table of the headings. Its rows move the reader.
func (r *reader) sections() *table {
	t := &table{
		kind: "sections", scope: r.title.scope, verb: "Go to", noun: [2]string{"section", "sections"}, sortCol: -1,
		cols: []column{{title: "NAME", least: 30}, {title: "POSITION", right: true}},
		open: func(m *model, rec record) tea.Cmd {
			m.pop()
			r.goTo(rec.index)

			return nil
		},
	}

	for _, h := range r.page.heads {
		percent := 100 * h.Line / len(r.page.lines)
		t.add(nil, word(indented(h)), cell{text: fmt.Sprintf("%d%%", percent), num: float64(h.Line)})
	}

	t.cursor = max(0, r.section())

	return t
}

func (r *reader) wheel(_ *model, _, _, by int) { r.scroll(3 * by) }

// note says how far the text has scrolled.
func (r *reader) note() string {
	n := len(r.page.lines)

	var out []string

	switch {
	case r.filter != "" && len(r.found) == 0:
		out = append(out, "no match")
	case r.filter != "":
		out = append(out, fmt.Sprintf("match %d of %d", r.at+1, len(r.found)))
	}

	switch {
	case n <= r.rows:
	case r.kind != readKind:
		out = append(out, position(r.top, r.rows, n))
	default:
		if r.res.post != nil && r.filter == "" && r.top < r.limit() {
			left := math.Ceil(float64((n-r.top)*r.res.post.Minutes()) / float64(n))
			out = append(out, fmt.Sprintf("%.0f min left", left))
		}

		out = append(out, fmt.Sprintf("%d%%", int(100*r.seen())))
	}

	return strings.Join(out, "   ")
}

// seen is the part of the text from the start to the last line that shows.
func (r *reader) seen() float64 {
	n := len(r.page.lines)

	return float64(min(n, r.top+r.rows)) / float64(n)
}

// progress is how much of a text to read the visitor has seen, from 0 to 1. It
// is 0 when the whole text fits, and on every other kind of reader.
func (r *reader) progress() float64 {
	if r.kind != readKind || len(r.page.lines) <= r.rows {
		return 0
	}

	return r.seen()
}

func (r *reader) draw(m *model, y int) []string {
	f := frame{title: &r.title, note: r.note(), w: r.w, h: r.h, focused: m.focused(r)}
	f.title.filter = r.filter

	f.read = r.progress()

	var lines []string

	if r.tall {
		lines = append(lines, "")
	}

	aside := r.aside(m, y+1+len(lines))

	for i := range r.rows {
		l := ""
		if r.top+i < len(r.page.lines) && (m.top() != r || !r.hides(r.top+i)) {
			l = blanks(r.inset-1) + r.line(r.top+i)
		}

		if i < len(aside) {
			l = pad(l, r.asideAt()-3) + aside[i]
		}

		lines = append(lines, l)
	}

	return f.draw(lines)
}

// asideAt is the column where the list of sections starts.
func (r *reader) asideAt() int { return r.inset + measure + asideGap }

// aside lists the sections beside the text on a wide window. A wide diagram
// takes its place.
func (r *reader) aside(m *model, y int) []string {
	x := r.asideAt()
	w := min(asideMax, r.w-2-x)

	hs := r.page.heads
	if r.kind != readKind || len(hs) == 0 || w < asideMin {
		return nil
	}

	for _, l := range r.page.lines[r.top:min(len(r.page.lines), r.top+r.rows)] {
		if width(l) > measure {
			return nil
		}
	}

	at := max(0, r.section())
	shown := min(len(hs), r.rows-1)
	from := scrollTo(at-shown/2, at, shown, len(hs))
	out := []string{"  " + sStrong.Render("SECTIONS")}

	for i := from; i < from+shown; i++ {
		st, mark := sText, sIdle.Render("│ ")
		if i == at {
			st, mark = sTitle, sFocus.Render("┃ ")
		}

		m.click(x-2, y+len(out), w+2, 1, func() tea.Cmd {
			r.goTo(i)

			return nil
		})

		h := hs[i]
		h.Text = cmp.Or(r.labels[h.Text], h.Text)
		out = append(out, mark+st.Render(cut(indented(h), w)))
	}

	return out
}
