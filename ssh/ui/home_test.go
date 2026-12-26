package ui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/MacroPower/macropower.github.io/ssh/content"
)

func shownPanels(d *dashboard) []string {
	var out []string

	for _, p := range d.panels {
		if p.h > 0 {
			out = append(out, p.view)
		}
	}

	return out
}

func TestHomePanels(t *testing.T) {
	t.Parallel()

	all := []string{"posts", "projects", "cv", "links", "sponsors"}
	tcs := map[string]struct {
		w, h  int
		want  []string
		scope string
	}{
		"smallest":       {60, 20, all[:3], "roles"},
		"small":          {80, 24, all[:3], "roles"},
		"small and tall": {80, 40, all, "roles"},
		"short":          {100, 30, all[:3], "timeline"},
		"standard":       {120, 36, all, "timeline"},
		"large":          {200, 60, all, "timeline"},
	}

	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := start(t, tc.w, tc.h)
			assert.Equal(t, tc.want, shownPanels(m.home))
			assert.Equal(t, tc.scope, m.home.panels[2].scope)

			// The same panels remain while a bar takes three rows.
			press(m, ":")
			assert.Equal(t, tc.want, shownPanels(m.home))
		})
	}
}

func TestFocus(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	views := func(key string, n int) []string {
		var out []string

		for range n {
			press(m, key)

			out = append(out, m.home.focused().view)
		}

		return out
	}

	assert.Equal(t, "posts", m.home.focused().view)
	assert.Equal(t, []string{"projects", "cv", "links", "sponsors", "posts"}, views("tab", 5))
	assert.Equal(t, []string{"sponsors", "links", "cv", "projects", "posts"}, views("shift+tab", 5))

	// Tab skips the panels that do not show, and a panel that a smaller window
	// hides loses the focus.
	press(m, "shift+tab")
	resize(m, 80, 24)
	assert.Equal(t, "posts", m.home.focused().view)
	assert.Equal(t, []string{"projects", "cv", "posts"}, views("tab", 3))

	// Each panel keeps its row.
	press(m, "down", "down", "tab", "down", "tab", "tab")
	assert.Equal(t, 2, m.home.focused().cursor)
	assert.Equal(t, 1, m.home.panels[1].cursor)
}

func TestFocusedFrame(t *testing.T) {
	t.Parallel()

	m := start(t, 80, 24)
	side := sFocus.Render("│")

	framed := func() int { return strings.Count(m.View().Content, side) / 2 }
	assert.Equal(t, m.home.focused().h-2, framed())
	press(m, "tab")
	assert.Equal(t, m.home.focused().h-2, framed())
	press(m, ":")
	assert.Equal(t, 1, framed(), "only the open bar has a blue frame")
}

func TestPanelScrolls(t *testing.T) {
	t.Parallel()

	m := start(t, 80, 24)
	press(m, "tab")

	p := m.home.focused()
	for i := range p.rows {
		m.View()
		assert.Equal(t, i, p.cursor)
		assert.True(t, p.cursor >= p.top && p.cursor < p.top+p.shown(), "row %d shows", i)
		press(m, "j")
	}

	assert.Equal(t, len(p.rows)-1, p.cursor)
	assert.Contains(t, strings.Join(screenLines(m), "\n"), fmt.Sprintf("of %d", len(p.rows)))
	press(m, "g")
	assert.Zero(t, p.cursor)
	press(m, "G", "k")
	assert.Equal(t, len(p.rows)-2, p.cursor)
}

func TestLinksGrid(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	press(m, "tab", "tab", "tab")

	p := m.home.focused()
	require.Equal(t, 2, p.count())
	press(m, "down", "right")
	assert.Equal(t, 1+p.perColumn(), p.cursor)
	press(m, "right")
	assert.Equal(t, 1+p.perColumn(), p.cursor, "the last column")
	press(m, "left")
	assert.Equal(t, 1, p.cursor)
}

func TestHomeOpens(t *testing.T) {
	t.Parallel()

	tcs := map[string]struct {
		keys, want []string
	}{
		"post":             {[]string{"down", "enter"}, []string{"home", "introducing-kat"}},
		"project":          {[]string{"tab", "enter"}, []string{"home", "describe"}},
		"role":             {[]string{"tab", "tab", "down", "enter"}, []string{"home", "jacob-colvin"}},
		"yaml of a role":   {[]string{"tab", "tab", "y"}, []string{"home", "yaml"}},
		"describe a post":  {[]string{"d"}, []string{"home", "describe"}},
		"filter posts":     {[]string{"/", "nix"}, []string{"home", "posts"}},
		"filter projects":  {[]string{"tab", "/", "kat"}, []string{"home", "projects"}},
		"describe sponsor": {[]string{"shift+tab", "d"}, []string{"home", "describe"}},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := start(t, 120, 36)
			press(m, tc.keys...)
			fits(t, m, name)
			assert.Equal(t, tc.want, crumbs(m))
			press(m, "esc", "esc")
			assert.Equal(t, []string{"home"}, crumbs(m))
		})
	}

	m := start(t, 120, 36)
	press(m, "tab", "tab", "down", "enter")

	r := topAs[*reader](t, m)
	assert.Contains(t, r.page.heads[r.section()].Text, "Kubernetes", "the CV opens at the role")
}

func TestHeights(t *testing.T) {
	t.Parallel()

	bands := []band{{base: 10, full: 21}, {base: 9, full: 9}, {base: 8, full: 8}}
	tcs := map[string]struct {
		h    int
		want []int
	}{
		"base":                      {27, []int{10, 9, 8}},
		"the hidden rows grow":      {32, []int{15, 9, 8}},
		"spare rows spread":         {41, []int{22, 10, 9}},
		"the tallest shrinks first": {25, []int{9, 8, 8}},
		"every band keeps one row":  {12, []int{4, 4, 4}},
	}

	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			d := &dashboard{bands: bands}
			assert.Equal(t, tc.want, d.heights(tc.h))
		})
	}
}

func TestTimeline(t *testing.T) {
	t.Parallel()

	site := &content.Site{CV: content.CV{
		Roles: []content.Role{
			{Title: "New (Area)", Start: "January 2025", End: "Current"},
			{Title: "Old", Start: "January 2024", End: "December 2024"},
		},
		Education: content.Education{Degree: "Degree", Start: "January 2023", End: "January 2023"},
	}}
	now := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)
	rows := append(roleResources(site, now), educationResource(site))

	// 48 months on 48 columns.
	head, line := timelineColumns(now)(rows, 2+43+48)
	assert.Equal(
		t,
		" ROLE                          STATUS                  2024        2025        2026",
		head.plain.String(),
	)

	chart := func(r *resource) string { return string([]rune(line(r).plain.String())[43:]) }
	assert.Equal(t, strings.Repeat(" ", 12)+dot+strings.Repeat(" ", 11)+strings.Repeat(block, 24), chart(rows[0]))
	assert.Equal(t, strings.Repeat(" ", 12)+strings.Repeat(block, 12)+dot+strings.Repeat(" ", 11)+dot, chart(rows[1]))
	assert.Equal(t, block, chart(rows[2])[:len(block)], "a short entry has a bar")
	assert.Equal(t, "New", rows[0].label)
}

func TestCursorKeepsBars(t *testing.T) {
	t.Parallel()

	r := &row{}
	r.put(1, sRow, "kat")
	r.gauge(6, sBar, 3)
	r.right(11, sRow, "7")

	want := sCursor.Render(" kat  ") + sBar.Render(strings.Repeat(block, 3)) + sCursor.Render("  7  ")
	assert.Equal(t, want, r.render(14, true))
}

func TestRolesPanel(t *testing.T) {
	t.Parallel()

	for w := 60; w < timelineMin; w++ {
		m := start(t, w, 24)
		text := strings.Join(screenLines(m), "\n")
		assert.Contains(t, text, "Senior SRE, Kubernetes ", "at %d columns", w)
		assert.Equal(t, w >= 79, strings.Contains(text, "STATUS"), "at %d columns", w)
	}
}

func TestStarBars(t *testing.T) {
	t.Parallel()

	var rows []*resource

	for _, stars := range []int{100, 50, 1, 0} {
		rows = append(rows, &resource{name: "p", project: &content.Project{Stars: stars}})
	}

	_, line := starColumns(rows, 38)

	var got []int

	for _, r := range rows {
		got = append(got, strings.Count(line(r).plain.String(), block))
	}

	assert.Equal(t, []int{28, 14, 1, 0}, got)
}
