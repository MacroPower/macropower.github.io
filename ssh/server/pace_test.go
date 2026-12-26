package server

import (
	"strconv"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"

	tea "charm.land/bubbletea/v2"
)

// counter shows how many keys it got.
type counter struct{ keys, draws int }

func (c *counter) Init() tea.Cmd { return nil }

func (c *counter) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(tea.KeyPressMsg); ok {
		c.keys++
	}

	return c, nil
}

func (c *counter) View() tea.View {
	c.draws++
	return tea.NewView(strconv.Itoa(c.keys))
}

func TestPacedModel(t *testing.T) {
	t.Parallel()

	key := tea.KeyPressMsg{Code: tea.KeyDown}

	// Send does what Bubble Tea does for an event, and returns the screen.
	send := func(m *pacedModel, msgs chan tea.Msg, msg tea.Msg) string {
		_, cmd := m.Update(msg)
		if cmd != nil {
			go func() { msgs <- cmd() }()
		}

		return m.View().Content
	}

	t.Run("draws a key after a pause at once", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			m, msgs := newPacedModel(&counter{}), make(chan tea.Msg, 10)
			assert.Equal(t, "0", m.View().Content)
			time.Sleep(time.Second)
			assert.Equal(t, "1", send(m, msgs, key))
		})
	})

	t.Run("skips draws but no keys", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			app := &counter{}
			m, msgs := newPacedModel(app), make(chan tea.Msg, 10)
			m.View()

			for range 1000 {
				time.Sleep(time.Millisecond)

				select {
				case msg := <-msgs:
					send(m, msgs, msg)
				default:
				}

				send(m, msgs, key)
			}

			assert.Equal(t, 1000, app.keys)
			assert.InDelta(t, 30, app.draws, 3)

			// The last keys show without another event from the visitor.
			assert.Equal(t, "1000", send(m, msgs, <-msgs))
			time.Sleep(time.Second)
			assert.Empty(t, msgs, "the timer runs only while a draw is due")
		})
	})

	t.Run("keeps the limit after a resize", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			app := &counter{}
			m, msgs := newPacedModel(app), make(chan tea.Msg, 100)
			m.View()

			for i := range 1000 {
				time.Sleep(time.Millisecond)

				select {
				case msg := <-msgs:
					send(m, msgs, msg)
				default:
				}

				if i%100 == 50 && i < 500 {
					send(m, msgs, tea.WindowSizeMsg{Width: 80 + i, Height: 24})
				}

				send(m, msgs, key)
			}

			assert.InDelta(t, 30+5, app.draws, 3, "one more draw for each size")
			send(m, msgs, <-msgs)
		})
	})

	t.Run("draws a new size at once", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			m, msgs := newPacedModel(&counter{}), make(chan tea.Msg, 10)
			m.View()
			assert.Equal(t, "0", send(m, msgs, key))
			assert.Equal(t, "1", send(m, msgs, tea.WindowSizeMsg{Width: 80, Height: 24}))
			time.Sleep(time.Second)
			send(m, msgs, <-msgs)
		})
	})
}
