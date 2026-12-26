package ui

import (
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/MacroPower/macropower.github.io/ssh/content"
)

const (
	// TimelineMin is the least window width for the timeline. A smaller
	// window lists the roles beside the projects instead.
	timelineMin = 100

	// GridMin is the least panel width for two columns of links.
	gridMin = 72

	// BandMin is the least height of a panel, which shows one row.
	bandMin = tableEdge + 1
)

// dashboard is the home screen: a panel for each table. One panel has the
// focus and takes the keys.
type dashboard struct {
	now    time.Time
	panels []*panel // in the order that tab follows
	bands  []band
	focus  int
}

// band is a row of panels with the same height.
type band struct {
	panels []*panel
	base   int // the height to give before any band grows
	full   int // the height that shows every row
}

// panel is a short table on the dashboard.
type panel struct {
	view    string // the table that it stands for
	scope   string
	columns columns
	rows    []*resource

	cursor, top int
	x, y, w, h  int // the frame, in the body. A height of 0 hides the panel
}

func newDashboard(s *content.Site, now time.Time) *dashboard {
	posts := &panel{view: "posts", scope: "recent", columns: postColumns(now)}
	for i := range s.Posts {
		posts.rows = append(posts.rows, postResource(&s.Posts[i], now))
	}

	projects := &panel{view: "projects", scope: "stars", rows: projectResources(s, now), columns: starColumns}
	cv := &panel{view: "cv", rows: append(roleResources(s, now), educationResource(s))}

	// The left one of two columns is narrow, so the short URLs come first.
	links := &panel{view: "links", scope: "all", rows: linkResources(s), columns: urlColumns}
	slices.SortStableFunc(links.rows, func(a, b *resource) int { return longURL(a) - longURL(b) })

	sponsors := &panel{view: "sponsors", scope: "all", columns: urlColumns}
	for i := range s.Sponsors {
		sponsors.rows = append(sponsors.rows, sponsorResource(&s.Sponsors[i]))
	}

	return &dashboard{panels: []*panel{posts, projects, cv, links, sponsors}, now: now}
}

func longURL(r *resource) int {
	if width(addressOf(r)) > 26 {
		return 1
	}

	return 0
}

func (d *dashboard) crumb() string { return views[0] }

func (d *dashboard) view() string { return views[0] }

func (d *dashboard) focused() *panel { return d.panels[d.focus] }

func (d *dashboard) resource() *resource {
	p := d.focused()
	if len(p.rows) == 0 {
		return nil
	}

	return p.rows[p.cursor]
}

// layout picks the panels for the whole height of the body, so that they
// remain when a bar opens, and then divides the height that is left.
func (d *dashboard) layout(w, h, bar int) {
	posts, projects, cv, links, sponsors := d.panels[0], d.panels[1], d.panels[2], d.panels[3], d.panels[4]
	for _, p := range d.panels {
		p.h = 0
	}

	if w >= timelineMin {
		cv.scope, cv.columns = "timeline", timelineColumns(d.now)
		// The posts take the width that their titles need, up to 64 of 120.
		posts.w = min((w*64+60)/120, longest(posts.rows, titleOf)+postRest+2)
		projects.w, cv.w = w-posts.w, w
		d.bands = []band{newBand(10, posts, projects), newBand(9, cv)}
	} else {
		cv.scope, cv.columns = "roles", roleColumns
		posts.w = w
		projects.w = w / 2
		cv.w = w - projects.w
		d.bands = []band{newBand(10, posts), newBand(9, projects, cv)}
	}

	links.w = w * 2 / 3
	sponsors.w = w - links.w

	if last := newBand(8, links, sponsors); d.base()+last.base <= h+bar {
		d.bands = append(d.bands, last)
	}

	y := 0
	for i, n := range d.heights(h) {
		x := 0
		for _, p := range d.bands[i].panels {
			p.x, p.y, p.h = x, y, n
			x += p.w
		}

		y += n
	}

	if d.focused().h == 0 {
		d.focus = 0
	}
}

func newBand(base int, ps ...*panel) band {
	b := band{panels: ps, base: base}
	for _, p := range ps {
		n := len(p.rows)
		if p.grid() {
			n = (n + 1) / 2
		}

		b.full = max(b.full, n+tableEdge)
	}

	return b
}

func (d *dashboard) base() int {
	n := 0
	for _, b := range d.bands {
		n += b.base
	}

	return n
}

// heights divides h between the bands. The band that hides the most rows
// grows first, and the tallest band shrinks first.
func (d *dashboard) heights(h int) []int {
	out := make([]int, len(d.bands))
	for i, b := range d.bands {
		out[i] = b.base
	}

	for left := h - d.base(); left > 0; left-- {
		at := 0
		for i, b := range d.bands {
			if b.full-out[i] > d.bands[at].full-out[at] {
				at = i
			}
		}

		out[at]++
	}

	for over := d.base() - h; over > 0; over-- {
		at := 0
		for i := range out {
			if out[i] >= out[at] && out[i] > bandMin {
				at = i
			}
		}

		out[at]--
	}

	return out
}

func (d *dashboard) hints() []hint {
	open := "Open"
	if v := d.focused().view; v == "links" || v == "sponsors" {
		open = copyVerb
	}

	return []hint{
		{show: "enter", what: open, rank: 1},
		{show: "tab", what: "Next panel", rank: 2},
		{show: "↑↓", key: "down", what: "Move", rank: 7},
		{show: "/", what: "Search", rank: 3},
		{show: ":", what: "Command", rank: 4},
		hintHelp, hintAliases, hintQuit,
	}
}

func (d *dashboard) key(m *model, k string) (tea.Cmd, bool) {
	p := d.focused()

	switch k {
	case "tab":
		d.next(1)
	case "shift+tab":
		d.next(-1)
	case "down", "j":
		p.move(1)
	case "up", "k":
		p.move(-1)
	case "right", "l":
		p.across(1)
	case "left", "h":
		p.across(-1)
	case "pgdown", "space", "ctrl+f", "ctrl+d":
		p.move(p.shown())
	case "pgup", "b", "ctrl+b", "ctrl+u":
		p.move(-p.shown())
	case "home", "g":
		p.cursor = 0
	case "end", "G":
		p.move(len(p.rows))
	case "enter":
		if r := d.resource(); r != nil {
			return m.show(r), true
		}

	case "/":
		cmd := m.open(p.view)
		m.openBar('/')

		return cmd, true

	default:
		return nil, false
	}

	return nil, true
}

// next moves the focus to the next panel that shows, by 1 or -1.
func (d *dashboard) next(by int) {
	n := len(d.panels)
	for range n {
		d.focus = (d.focus + by + n) % n
		if d.focused().h > 0 {
			return
		}
	}
}

func (d *dashboard) wheel(_ *model, x, y, by int) {
	for i, p := range d.panels {
		if x >= p.x && x < p.x+p.w && y >= p.y && y < p.y+p.h {
			d.focus = i

			p.move(by)
		}
	}
}

func (d *dashboard) draw(m *model, y int) []string {
	var out []string

	for _, b := range d.bands {
		var lines []string

		for i, p := range b.panels {
			if i == 0 {
				lines = d.drawPanel(m, p, y)
			} else {
				lines = beside(lines, d.drawPanel(m, p, y))
			}
		}

		out = append(out, lines...)
	}

	return out
}

func (d *dashboard) drawPanel(m *model, p *panel, y int) []string {
	focused := p == d.focused()
	shown := min(len(p.rows), p.shown())
	p.top = scrollTo(p.top, p.cursor, shown, len(p.rows))
	f := frame{
		title: &title{kind: p.view, scope: p.scope, count: len(p.rows)},
		w:     p.w, h: p.h, focused: focused && m.bar == nil,
	}

	if focused {
		f.note = position(p.top, shown, len(p.rows))
	}

	lines := make([]string, p.h-2)
	per, left := p.perColumn(), 0

	for col := range p.count() {
		last := min(p.top+shown, p.top+(col+1)*per)
		rows := p.rows[min(last, p.top+col*per):last]

		// The first of two columns takes what its rows need, up to half of
		// the panel.
		w := p.w - 2 - left
		if col == 0 && p.count() == 2 {
			w = min(p.w/2-2, nameWidth(rows)+longest(rows, addressOf)+2)
		}

		header, line := p.columns(p.sizing(rows), w)
		lines[0] += header.render(w, false)

		for i := range per {
			if i >= len(rows) {
				lines[1+i] += blanks(w)

				continue
			}

			at := p.top + col*per + i
			lines[1+i] += line(rows[i]).render(w, focused && at == p.cursor)
			m.click(p.x+1+left, y+p.y+2+i, w, 1, func() tea.Cmd { return d.pick(m, p, at) })
		}

		left += w
	}

	m.click(p.x, y+p.y, p.w, p.h, func() tea.Cmd { d.focus = slices.Index(d.panels, p); return nil })

	return f.draw(lines)
}

// pick selects a row, or opens it when it is selected.
func (d *dashboard) pick(m *model, p *panel, i int) tea.Cmd {
	if p == d.focused() && p.cursor == i {
		return m.show(p.rows[i])
	}

	d.focus, p.cursor = slices.Index(d.panels, p), i

	return nil
}

// grid reports whether the panel has room for two columns of links.
func (p *panel) grid() bool { return p.view == "links" && p.w >= gridMin }

// count is the number of columns of rows. One column is enough when it shows
// every row.
func (p *panel) count() int {
	if p.grid() && len(p.rows) > p.h-tableEdge {
		return 2
	}

	return 1
}

func (p *panel) perColumn() int {
	n := p.h - tableEdge
	if p.count() == 2 {
		n = min(n, (len(p.rows)+1)/2)
	}

	return max(0, n)
}

// sizing returns the rows that decide the widths of a column that shows rows.
// A single column keeps its widths as it scrolls.
func (p *panel) sizing(rows []*resource) []*resource {
	if p.count() == 1 {
		return p.rows
	}

	return rows
}

// shown is the number of rows that the panel has room for.
func (p *panel) shown() int { return p.perColumn() * p.count() }

func (p *panel) move(by int) { p.cursor = max(0, min(p.cursor+by, len(p.rows)-1)) }

// across moves to the row beside this one in the other column.
func (p *panel) across(by int) {
	if p.count() < 2 {
		return
	}

	per := p.perColumn()
	if to := p.cursor + by*per; to >= p.top && to < min(p.top+2*per, len(p.rows)) {
		p.cursor = to
	}
}
