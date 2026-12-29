package ui

import (
	"fmt"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/charmbracelet/colorprofile"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	tea "charm.land/bubbletea/v2"

	"github.com/MacroPower/macropower.github.io/ssh/visitor"
)

// invite starts a session of the hidden login name, without the events that
// Bubble Tea sends at its start.
func invite(t *testing.T) *cameo {
	t.Helper()

	site, err := loadSite()
	require.NoError(t, err)

	c, ok := New(site).Model(visitor.New(cameoUser, "", "", "")).(*cameo)
	require.True(t, ok)

	return c
}

// greet sends the events that Bubble Tea sends at its start, and returns the
// command of the last one.
func greet(c *cameo, w, h int, p colorprofile.Profile) tea.Cmd {
	c.Update(tea.EnvMsg{"TERM=xterm-256color"})
	c.Update(tea.ColorProfileMsg{Profile: p})

	_, cmd := c.Update(tea.WindowSizeMsg{Width: w, Height: h})

	return cmd
}

func TestCameoUser(t *testing.T) {
	t.Parallel()

	site, err := loadSite()
	require.NoError(t, err)

	a := New(site)
	tcs := map[string]struct {
		user string
		want bool
	}{
		"rick":              {user: "rick", want: true},
		"upper case":        {user: "Rick"},
		"longer":            {user: "ricky"},
		"space":             {user: "rick "},
		"control character": {user: "ri\x00ck"},
		"none":              {},
	}

	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, got := a.Model(visitor.New(tc.user, "", "", "")).(*cameo)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestCameo(t *testing.T) {
	t.Parallel()

	preload(t)
	synctest.Test(t, func(t *testing.T) {
		c := invite(t)
		assert.Equal(t, " ", c.View().Content)

		began := time.Now()
		cmd := greet(c, 120, 36, colorprofile.ANSI256)
		frames, bells := 0, 0

		for !c.over {
			require.NotNil(t, cmd)

			msg := cmd()
			if raw, ok := msg.(tea.RawMsg); ok {
				frames++
				bells += strings.Count(fmt.Sprint(raw.Msg), "\a")
			}

			assert.Equal(t, " ", c.View().Content)

			_, cmd = c.Update(msg)
		}

		assert.True(t, quits(cmd))
		assert.InDelta(t, 17, time.Since(began).Seconds(), 0.5, "it plays one time")
		assert.InDelta(t, 17*12+len(encoreNotes), frames, 3)
		assert.Len(t, encoreNotes, bells)
		assert.Equal(t, " ", c.View().Content, "the app does not show at the end")
		assert.Empty(t, c.Refusal())

		// Events can arrive before Bubble Tea quits.
		assert.Nil(t, greet(c, 120, 36, colorprofile.ANSI256))
		assert.Nil(t, c.encore, "it does not play again")
	})
}

// Bubble Tea sends the first events in any order.
func TestCameoWaitsForTheTerminal(t *testing.T) {
	t.Parallel()

	events := []tea.Msg{
		tea.EnvMsg{"TERM=tmux-256color"},
		tea.ColorProfileMsg{Profile: colorprofile.ANSI256},
		tea.WindowSizeMsg{Width: 120, Height: 36},
	}
	for i := range events {
		t.Run(fmt.Sprintf("%T last", events[i]), func(t *testing.T) {
			t.Parallel()

			c := invite(t)
			for n := range events {
				assert.Nil(t, c.encore)
				c.Update(events[(i+1+n)%len(events)])
			}

			assert.NotNil(t, c.encore)
			assert.True(t, c.tmux)
		})
	}

	// A terminal can report 24-bit color that its name does not promise.
	c := invite(t)
	assert.Nil(t, greet(c, 120, 36, colorprofile.ANSI))
	c.Update(tea.ColorProfileMsg{Profile: colorprofile.TrueColor})
	assert.NotNil(t, c.encore)
}

func TestCameoEnds(t *testing.T) {
	t.Parallel()

	preload(t)

	tcs := map[string]struct {
		msg  tea.Msg
		ends bool
	}{
		"key":    {msg: tea.KeyPressMsg{Code: 'x', Text: "x"}, ends: true},
		"ctrl+c": {msg: tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}, ends: true},
		"click":  {msg: tea.MouseClickMsg{Button: tea.MouseLeft}, ends: true},
		"wheel":  {msg: tea.MouseWheelMsg{Button: tea.MouseWheelDown}},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				early, playing := invite(t), invite(t)
				greet(playing, 120, 36, colorprofile.TrueColor)
				require.NotNil(t, playing.encore)

				for _, c := range []*cameo{early, playing} {
					_, cmd := c.Update(tc.msg)
					began := time.Now()

					assert.Equal(t, tc.ends, quits(cmd))
					assert.Equal(t, " ", c.View().Content)
					assert.Empty(t, c.Refusal())

					if tc.ends {
						assert.Equal(t, encoreDelay, time.Since(began), "Bubble Tea gets time to write the last frame")
					}
				}
			})
		})
	}
}

func TestCameoRefuses(t *testing.T) {
	t.Parallel()

	refuses := func(c *cameo, cmd tea.Cmd, want string) {
		t.Helper()
		assert.True(t, quits(cmd))
		assert.Nil(t, c.encore)
		assert.Contains(t, c.Refusal(), want)
		assert.Equal(t, " ", c.View().Content)
	}

	c := invite(t)
	refuses(c, greet(c, 60, 20, colorprofile.TrueColor), "64 by 24")

	c = invite(t)
	require.Nil(t, greet(c, 120, 36, colorprofile.ANSI))

	_, cmd := c.Update(cameoDue{})
	refuses(c, cmd, "256 colors")

	// Some clients never learn the size of their window.
	c = invite(t)
	require.Nil(t, greet(c, 0, 0, colorprofile.ANSI256))

	_, cmd = c.Update(cameoDue{})
	refuses(c, cmd, "64 by 24")

	// The plays of the command count toward the same limit.
	site, err := loadSite()
	require.NoError(t, err)

	a := New(site)
	m, ok := a.Model(visitor.Facts{User: "jane"}).(*model)
	require.True(t, ok)
	resize(m, 120, 36)

	for range encoreBurst {
		press(m, ":", encoreName, "enter", "esc")
	}

	c, ok = a.Model(visitor.Facts{User: cameoUser}).(*cameo)
	require.True(t, ok)
	refuses(c, greet(c, 120, 36, colorprofile.TrueColor), "Try again")
}

func TestCameoIsHidden(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 200)
	press(m, "?")
	assert.NotContains(t, plainText(m.View().Content), cameoUser)
}
