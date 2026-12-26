package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	tea "charm.land/bubbletea/v2"

	"github.com/MacroPower/macropower.github.io/ssh/content"
)

// timeline is a small site with one or more events of every kind.
func timeline() *content.Site {
	return &content.Site{
		Host: "example.com",
		Posts: []content.Post{{
			Slug: "hello", Title: "Hello", URL: "https://example.com/hello/",
			Date: time.Date(2026, time.March, 5, 0, 0, 0, 0, time.UTC),
		}},
		Projects: []content.Project{
			{Name: "old", Description: "An old tool", Updated: "2022-06-15", Stars: 9},
			{Name: "tool", Description: "A tool", Updated: "2026-04-01"},
		},
		CV: content.CV{
			Roles: []content.Role{
				{Title: "Lead (Platform)", Start: "March 2025", End: content.CurrentRole},
				{Title: "Senior (Kubernetes)", Start: "January 2023", End: "February 2025"},
				{Title: "Senior (Observability)", Start: "January 2021", End: "January 2023"},
				{Title: "Junior", Start: "May 2016", End: "May 2016"},
			},
			Education: content.Education{Degree: "B.S. Tests", Start: "August 2015", End: "April 2020"},
		},
	}
}

func TestEvents(t *testing.T) {
	t.Parallel()

	var got []string

	for _, r := range eventsTable(timeline(), today).visible() {
		cells := make([]string, len(r.cells))
		for i, c := range r.cells {
			cells[i] = c.text
		}

		got = append(got, strings.Join(cells, " | "))
	}

	assert.Equal(t, []string{
		"267d | Normal | Updated | project/tool | A tool",
		"294d | Normal | Published | post/hello | Hello",
		"663d | Normal | Promoted | role/lead | Lead (Platform)",
		"691d | Normal | Completed | role/senior-kubernetes | Senior (Kubernetes)",
		"3y358d | Normal | Transferred | role/senior-kubernetes | Senior (Kubernetes)",
		"3y358d | Normal | Completed | role/senior-observability | Senior (Observability)",
		"4y193d | Normal | Updated | project/old | An old tool",
		"5y358d | Normal | Promoted | role/senior-observability | Senior (Observability)",
		"6y268d | Normal | Graduated | education/bs-tests | B.S. Tests",
		"10y | Normal | Completed | role/junior | Junior",
		"10y | Normal | Hired | role/junior | Junior",
		"11y | Normal | Enrolled | education/bs-tests | B.S. Tests",
	}, got)
}

func TestEventsShowEverySource(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	press(m, ":", "ev", "enter")

	events := topAs[*table](t, m)
	rows := events.visible()
	cv := m.site.CV
	// Every role and the education start, and all but the current role end.
	assert.Len(t, rows, len(m.site.Posts)+len(m.site.Projects)+2*len(cv.Roles)+1)
	assert.IsNonDecreasing(t, func() []float64 {
		out := make([]float64, len(rows))
		for i, r := range rows {
			out[i] = r.cells[0].num
		}

		return out
	}(), "the newest event comes first")
	assert.Regexp(t, `^│ AGE↑ +TYPE +REASON +OBJECT +MESSAGE`, screenLines(m)[8])
}

func TestEventsOpen(t *testing.T) {
	t.Parallel()

	tcs := map[string]struct{ filter, crumb, text string }{
		"post":      {"post/nix-everything", "nix-everything", "Nix Everything"},
		"project":   {"project/kat", "describe", "Kind:"},
		"role":      {"transferred", "jacob-colvin", "Senior Site Reliability Engineer (Kubernetes)"},
		"education": {"graduated", "jacob-colvin", "B.S. Information Technology"},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := start(t, 120, 36)
			press(m, ":", "events", "space", tc.filter, "enter")
			require.Len(t, topAs[*table](t, m).visible(), 1)

			press(m, "enter")
			assert.Equal(t, []string{"home", "events", tc.crumb}, crumbs(m))
			assert.Contains(t, strings.Join(screenLines(m), "\n"), tc.text)

			press(m, "esc")
			assert.Equal(t, []string{"home", "events"}, crumbs(m))
		})
	}
}

func TestEventColumns(t *testing.T) {
	t.Parallel()

	tcs := map[string]struct {
		w    int
		want string
	}{
		"60":  {60, "AGE↑ REASON OBJECT"},
		"80":  {80, "AGE↑ REASON OBJECT MESSAGE"},
		"120": {120, "AGE↑ TYPE REASON OBJECT MESSAGE"},
		"160": {160, "AGE↑ TYPE REASON OBJECT MESSAGE"},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			events := eventsTable(start(t, 80, 24).site, today)
			head := events.header(events.places(tc.w - 6))
			assert.Equal(t, tc.want, strings.Join(strings.Fields(head.plain.String()), " "))
		})
	}
}

func TestEventsSortByEveryHeader(t *testing.T) {
	t.Parallel()

	m := start(t, 160, 36)
	press(m, ":", "events", "enter")

	events := topAs[*table](t, m)
	for col, p := range events.places(154) {
		m.View()

		reverse := col == events.sortCol

		m.Update(tea.MouseClickMsg{X: 2 + p.x, Y: m.bodyY() + 1, Button: tea.MouseLeft})
		assert.Equal(t, col, events.sortCol)
		assert.Equal(t, reverse, events.desc)
	}
}
