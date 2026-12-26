package server

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

// frameInterval is the least time between two draws of the app. Bubble Tea
// draws after every event, and a held key or a trackpad sends events faster
// than a small server draws. Without this limit, the app keeps drawing long
// after the release.
const frameInterval = time.Second / 30

// pacedModel is a [tea.Model] that gives every event to its app but limits how
// often the app draws. An event after a pause draws at once.
type pacedModel struct {
	app     tea.Model
	view    tea.View
	drawn   time.Time // when the last draw ended
	stale   bool      // view does not show the last event
	waiting bool      // a frameMsg is on its way
	resized bool      // view does not fit the window, so the draw cannot wait
}

// frameMsg arrives when the next draw is due.
type frameMsg struct{}

func newPacedModel(app tea.Model) *pacedModel { return &pacedModel{app: app, stale: true} }

// Init implements [tea.Model].
func (m *pacedModel) Init() tea.Cmd { return m.app.Init() }

// Update implements [tea.Model].
func (m *pacedModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(frameMsg); ok {
		m.waiting = false
		return m, nil
	}

	var cmd tea.Cmd

	m.app, cmd = m.app.Update(msg)
	m.stale = true
	if _, ok := msg.(tea.WindowSizeMsg); ok {
		m.resized = true
		return m, cmd
	}

	left := frameInterval - time.Since(m.drawn)
	if left <= 0 || m.waiting {
		return m, cmd
	}

	m.waiting = true

	return m, tea.Batch(cmd, tea.Tick(left, func(time.Time) tea.Msg { return frameMsg{} }))
}

// View implements [tea.Model].
func (m *pacedModel) View() tea.View {
	if m.resized || m.stale && !m.waiting {
		m.view, m.stale, m.resized, m.drawn = m.app.View(), false, false, time.Now()
	}

	return m.view
}
