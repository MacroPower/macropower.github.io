package ui

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"

	tea "charm.land/bubbletea/v2"
)

// The columns of the wide header, which shows facts, views, and keys. The
// house and a second column of keys show when the window has room for them.
const (
	headerRows = 6

	factsAt = 1
	viewsAt = 38
	keysAt  = 56
	moreAt  = 77

	headerMinWidth = 76
	houseMinWidth  = 93
	moreMinWidth   = 115
)

// hint is a key that works on the current screen.
type hint struct {
	show string // the key as text
	key  string // the key that a click presses, when it is not show
	what string
	rank int // a narrow window shows the lowest ranks
}

// The hints that most screens share.
var (
	hintHelp    = hint{show: "?", what: "Help", rank: 3}
	hintQuit    = hint{show: "q", what: "Quit", rank: 9}
	hintAliases = hint{show: "ctrl-a", key: "ctrl+a", what: "Aliases", rank: 10}
)

// width counts the columns of the hint on one row.
func (h hint) width() int { return width(h.show) + 3 + width(h.what) }

// hints are the keys of the current screen. The first press of esc clears a
// filter that is no longer open.
func (m *model) hints() []hint {
	hs := m.top().hints()

	if s, ok := m.top().(searcher); ok && m.bar == nil && s.query() != "" {
		for i := range hs {
			if hs[i].show == "esc" {
				hs[i].what = "Clear"
			}
		}
	}

	return hs
}

func (m *model) press(h hint) func() tea.Cmd {
	return func() tea.Cmd { return m.key(cmp.Or(h.key, h.show)) }
}

// best keeps the hints of the lowest ranks that keep accepts, in their own
// order.
func best(hs []hint, keep func(hint) bool) []hint {
	ranked := slices.Clone(hs)
	slices.SortStableFunc(ranked, func(a, b hint) int { return cmp.Compare(a.rank, b.rank) })

	kept := map[string]bool{}
	for _, h := range ranked {
		if keep(h) {
			kept[h.show] = true
		}
	}

	return slices.DeleteFunc(slices.Clone(hs), func(h hint) bool { return !kept[h.show] })
}

// blank returns a screen without content.
func (m *model) blank() tea.View {
	v := tea.NewView(" ")
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	v.ReportFocus = true // for the notice that the server sends before the idle timeout
	v.BackgroundColor = lipgloss.Color(ground)
	v.ForegroundColor = lipgloss.Color(text)
	v.WindowTitle = m.host() + " " + m.top().crumb()

	return v
}

// View implements [tea.Model].
func (m *model) View() tea.View {
	v := m.blank()
	v.ProgressBar = m.progressBar()
	v.Images = m.images()
	m.areas = m.areas[:0]

	// The clip draws on the blank screen.
	if m.w <= 0 || m.h <= 0 || m.encore != nil {
		return v
	}

	if m.small() {
		v.Content = m.sizeNotice()

		return v
	}

	lines := make([]string, 0, m.h)
	if m.wide() {
		lines = append(lines, m.header()...)
	} else {
		lines = append(lines, m.nav())
	}

	if m.bar != nil {
		var rows []string

		rows, v.Cursor = m.bar.draw(m.w, len(lines))
		lines = append(lines, rows...)
	}

	lines = append(lines, m.top().draw(m, len(lines))...)
	if s, ok := m.top().(*shell); ok {
		v.Cursor = s.cursor()
	}

	if !m.wide() {
		lines = append(lines, m.keys(len(lines)))
	}

	lines = append(lines, m.crumbs(len(lines)))
	if m.tall() {
		lines = append(lines, m.message())
	}

	v.Content = m.trail.limit(m.reduce(strings.Join(lines, "\n")))

	return v
}

func (m *model) sizeNotice() string {
	s := fmt.Sprintf(
		"This site needs a window of at least %d by %d. This one is %d by %d.", minWidth, minHeight, m.w, m.h,
	)

	lines := wrap(s, m.w)
	for i, l := range lines {
		lines[i] = cut(l, m.w)
	}

	return strings.Join(lines[:min(len(lines), m.h)], "\n")
}

// current is the view that the screen belongs to.
func (m *model) current() string {
	for _, s := range slices.Backward(m.stack) {
		if v := s.view(); v != "" {
			return v
		}
	}

	return ""
}

// header returns the rows of the wide header and the blank row below them.
func (m *model) header() []string {
	n := headerRows
	if m.w >= moreMinWidth {
		n *= 2
	}

	hs := best(m.hints(), func(hint) bool { n--; return n >= 0 })

	// The labels of a column of keys line up after its longest key.
	labels := [2]int{8, 10}
	for i, h := range hs {
		labels[i/headerRows] = max(labels[i/headerRows], width(h.show)+3)
	}

	out := make([]string, headerRows+1)
	for i := range headerRows {
		r := &row{}
		if i < len(m.facts) {
			r.put(factsAt, sText, m.facts[i].label)

			if m.facts[i].label == contextLabel && !m.kube.resolves() {
				r.put(factsAt+10, sError, noHost)
			} else {
				r.put(factsAt+10, sValue, m.facts[i].value)
			}
		}

		name := sText
		if views[i] == m.current() {
			name = sStrong
		}

		r.put(viewsAt, sKey, fmt.Sprintf("<%d>", i))
		r.put(viewsAt+4, name, views[i])
		m.click(viewsAt, i, 4+len(views[i]), 1, func() tea.Cmd { return m.open(views[i]) })

		for at := i; at < len(hs); at += headerRows {
			x, label := keysAt, labels[0]
			if at >= headerRows {
				x, label = moreAt, labels[1]
			}

			r.put(x, sKey, "<"+hs[at].show+">")
			r.put(x+label, sText, hs[at].what)
			m.click(x, i, label+width(hs[at].what), 1, m.press(hs[at]))
		}

		out[i] = r.styled.String()
		if m.w >= houseMinWidth {
			out[i] = pad(out[i], m.w-houseWidth-2) + houseLines[i]
		}
	}

	return out
}

// nav is the header of one row.
func (m *model) nav() string {
	format, gap := "<%d>", 3

	names := width(strings.Join(views[:], ""))
	switch n := len(views); {
	case 1+names+4*n+3*(n-1) < m.w:
	case 1+names+4*n+2*(n-1) < m.w:
		gap = 2
	default:
		format, gap = "%d", 2
	}

	r := &row{x: 0}
	x := 1

	for i, v := range views {
		name := sText
		if v == m.current() {
			name = sValue
		}

		key := fmt.Sprintf(format, i)
		r.put(x, sKey, key)
		r.put(x+len(key)+1, name, v)

		w := len(key) + 1 + len(v)
		m.click(x, 0, w, 1, func() tea.Cmd { return m.open(v) })

		x += w + gap
	}

	return r.styled.String()
}

// keys is the row of hints for a window with a one-row header.
func (m *model) keys(y int) string {
	const gap = 3

	left := m.w - 2 + gap
	hs := best(m.hints(), func(h hint) bool {
		if h.width()+gap > left {
			return false
		}

		left -= h.width() + gap

		return true
	})

	r := &row{}
	x := 1

	for _, h := range hs {
		r.put(x, sKey, "<"+h.show+">")
		r.put(x+width(h.show)+3, sText, h.what)
		m.click(x, y, h.width(), 1, m.press(h))

		x += h.width() + gap
	}

	return r.styled.String()
}

// crumbs is the row of breadcrumbs. A window without a row for messages shows
// them here, at the right or in place of the breadcrumbs.
func (m *model) crumbs(y int) string {
	room := m.w - 2

	if m.flash != "" && !m.tall() {
		if left := room - 2 - width(m.flash); left >= m.crumbsWidth(crumbMin) {
			room = left
		} else {
			return " " + m.flashStyle().Render(cut(m.flash, m.w-2))
		}
	}

	limit := 60
	for limit > crumbMin && m.crumbsWidth(limit) > room {
		limit--
	}

	// A narrow window hides the breadcrumbs after home, up to the first that
	// leaves room for the rest.
	first, hidden := 1, 0
	for n := m.crumbsWidth(limit); n+hidden > room && first < len(m.stack)-1; first++ {
		n -= crumbWidth(m.stack[first], limit)
		hidden = 1 + width(ellipsis)
	}

	r := &row{}
	for i, s := range m.stack {
		if i > 0 && i < first {
			if i == 1 {
				r.put(r.x+1, sText, ellipsis)
			}

			continue
		}

		st := sCrumb
		if i == len(m.stack)-1 {
			st = sHere
		}

		c := " <" + cut(s.crumb(), limit) + "> "
		m.click(r.x+1, y, width(c), 1, func() tea.Cmd { m.stack = m.stack[:i+1]; return nil })
		r.put(r.x+1, st, c)
	}

	out := r.styled.String()
	if m.flash != "" && !m.tall() {
		out = pad(out, m.w-1-width(m.flash)) + m.flashStyle().Render(m.flash)
	}

	return out
}

// crumbMin is the least width of a name in the breadcrumbs.
const crumbMin = 8

func (m *model) crumbsWidth(limit int) int {
	n := -1
	for _, s := range m.stack {
		n += crumbWidth(s, limit)
	}

	return n
}

// crumbWidth counts the columns of a breadcrumb and of the space before it.
func crumbWidth(s screen, limit int) int { return min(width(s.crumb()), limit) + 5 }

func (m *model) flashStyle() style {
	if m.flashBad {
		return sError
	}

	return sText
}

// message is the row for messages below the breadcrumbs. It starts near the
// middle, away from them, unless the message needs more room.
func (m *model) message() string {
	x := max(1, min(m.w*46/120, m.w-1-width(m.flash)))

	return blanks(x) + m.flashStyle().Render(cut(m.flash, m.w-x-1))
}
