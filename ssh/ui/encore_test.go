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
)

// preload loads the site before a test uses a fake clock. That clock starts in
// the year 2000, when the site has no posts.
func preload(t *testing.T) {
	t.Helper()

	_, err := loadSite()
	require.NoError(t, err)
}

// watch runs the clip that cmd starts until it ends, as Bubble Tea does. It
// calls each before every event, and returns the frames.
func watch(m *model, cmd tea.Cmd, each func()) []string {
	var frames []string

	for m.encore != nil {
		msg := cmd()
		if raw, ok := msg.(tea.RawMsg); ok {
			frames = append(frames, fmt.Sprint(raw.Msg))
		}

		each()

		_, cmd = m.Update(msg)
	}

	return frames
}

func TestEncore(t *testing.T) {
	t.Parallel()

	preload(t)
	synctest.Test(t, func(t *testing.T) {
		m := start(t, 120, 36)
		press(m, "1")

		m.flash = ""
		before := m.View().Content
		began := time.Now()

		frames := watch(m, press(m, ":", "RR", "enter"), func() { assert.Equal(t, " ", m.View().Content) })

		assert.InDelta(t, 17, time.Since(began).Seconds(), 0.5, "it plays one time")
		assert.InDelta(t, 17*12+len(encoreNotes), len(frames), 3, "each note has its own time")
		assert.Contains(t, frames[0], "\x1b[1;13H", "it is in the middle")
		assert.Equal(t, before, m.View().Content, "the screen from before returns")
	})
}

func TestEncoreOnASlowConnection(t *testing.T) {
	t.Parallel()

	preload(t)
	synctest.Test(t, func(t *testing.T) {
		m := start(t, 80, 24)
		began := time.Now()
		frames := watch(m, press(m, ":", "rr", "enter"), func() { time.Sleep(200 * time.Millisecond) })

		assert.InDelta(t, 17, time.Since(began).Seconds(), 1, "it does not take longer")
		assert.Less(t, len(frames), 50, "it skips frames")

		bells := strings.Count(strings.Join(frames, ""), "\a")
		assert.Positive(t, bells)
		assert.Less(t, bells, len(encoreNotes), "the skipped notes merge")
	})
}

func TestEncoreRings(t *testing.T) {
	t.Parallel()

	preload(t)
	synctest.Test(t, func(t *testing.T) {
		m := start(t, 120, 36)
		cmd := press(m, ":", "rr", "enter")

		var bells []time.Duration

		for m.encore != nil {
			msg := cmd()
			if raw, ok := msg.(tea.RawMsg); ok {
				for range strings.Count(fmt.Sprint(raw.Msg), "\a") {
					bells = append(bells, time.Since(m.encore.began))
				}
			}

			_, cmd = m.Update(msg)
		}

		assert.Equal(t, encoreNotes, bells)
	})
}

func TestEncoreRingsOnce(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	press(m, ":", "rr", "enter")

	began := time.Now()
	last := encoreNotes[len(encoreNotes)-1]

	// The steps run in order, and each one draws the frame of its time.
	for _, step := range []struct {
		name   string
		played time.Duration
		resize bool
		want   int
	}{
		{name: "first note", played: 0, want: 1},
		{name: "between two notes", played: encoreNotes[1] - 1},
		{name: "same note after a resize", played: encoreNotes[1] - 1, resize: true},
		{name: "several notes", played: encoreNotes[4], want: 1},
		{name: "same notes after a resize", played: encoreNotes[4], resize: true},
		{name: "last notes", played: last, want: 1},
		{name: "after the last note", played: last + time.Second},
	} {
		if step.resize {
			m.Update(tea.WindowSizeMsg{Width: 140, Height: 40})
		}

		_, cmd := m.Update(encoreTick{at: began.Add(step.played), run: m.encore.run})
		raw, ok := cmd().(tea.RawMsg)
		require.True(t, ok, step.name)
		assert.Equal(t, step.want, strings.Count(fmt.Sprint(raw.Msg), "\a"), step.name)
	}
}

func TestEncoreRingsNoMoreAfterItsEnd(t *testing.T) {
	t.Parallel()

	tcs := map[string]tea.Msg{
		"key":    tea.KeyPressMsg{Code: 'x', Text: "x"},
		"ctrl+c": tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl},
		"click":  tea.MouseClickMsg{Button: tea.MouseLeft},
	}
	for name, end := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := start(t, 120, 36)
			press(m, ":", "rr", "enter")

			began, run := time.Now(), m.encore.run
			_, cmd := m.Update(encoreTick{at: began, run: run})
			frame := cmd()

			m.Update(end)

			for _, msg := range []tea.Msg{frame, encoreTick{at: began.Add(encoreNotes[1]), run: run}} {
				_, cmd := m.Update(msg)
				assert.Nil(t, cmd, "%T", msg)
			}
		})
	}
}

func TestEncoreEnds(t *testing.T) {
	t.Parallel()

	tcs := map[string]struct {
		msg   tea.Msg
		plays bool
	}{
		"key":           {msg: tea.KeyPressMsg{Code: 'q', Text: "q"}},
		"click":         {msg: tea.MouseClickMsg{Button: tea.MouseLeft}},
		"wheel":         {msg: tea.MouseWheelMsg{Button: tea.MouseWheelDown}, plays: true},
		"other window":  {msg: tea.WindowSizeMsg{Width: 100, Height: 40}, plays: true},
		"small window":  {msg: tea.WindowSizeMsg{Width: 80, Height: 24}},
		"other profile": {msg: tea.ColorProfileMsg{Profile: colorprofile.ANSI256}, plays: true},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := start(t, 120, 36)
			press(m, ":", "rr", "enter")
			require.NotNil(t, m.encore)

			_, cmd := m.Update(tc.msg)
			assert.Equal(t, tc.plays, m.encore != nil)
			assert.False(t, name == "key" && quits(cmd), "q ends only the clip")
		})
	}
}

func TestEncoreQuits(t *testing.T) {
	t.Parallel()

	preload(t)
	synctest.Test(t, func(t *testing.T) {
		m := start(t, 120, 36)
		tick := press(m, ":", "rr", "enter")()
		_, cmd := m.Update(tick)
		frame := cmd()
		require.IsType(t, tea.RawMsg{}, frame)

		quit := press(m, "ctrl+c")

		// Events can arrive before Bubble Tea quits.
		for _, msg := range []tea.Msg{
			tick,
			frame,
			tea.WindowSizeMsg{Width: 140, Height: 40},
			tea.WindowSizeMsg{Width: 80, Height: 24},
			tea.ColorProfileMsg{Profile: colorprofile.ANSI256},
			tea.KeyPressMsg{Code: 'x', Text: "x"},
			tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl},
			tea.MouseClickMsg{Button: tea.MouseLeft},
		} {
			_, cmd := m.Update(msg)
			assert.Nil(t, cmd, "%T starts nothing", msg)
			assert.Equal(t, " ", m.View().Content, "%T does not show the app", msg)
		}

		began := time.Now()

		assert.True(t, quits(quit))
		assert.Equal(t, encoreDelay, time.Since(began), "Bubble Tea gets time to write the last frame")
	})
}

// Bubble Tea clears the screen after a new size, so the next frame is whole and
// the ticks from before do nothing.
func TestEncoreAfterAResize(t *testing.T) {
	t.Parallel()

	preload(t)
	synctest.Test(t, func(t *testing.T) {
		m := start(t, 120, 36)
		tick := press(m, ":", "rr", "enter")()
		_, cmd := m.Update(tick)
		first, ok := cmd().(tea.RawMsg)
		require.True(t, ok)

		_, cmd = m.Update(tea.WindowSizeMsg{Width: 140, Height: 40})

		for _, old := range []tea.Msg{tick, first} {
			_, none := m.Update(old)
			assert.Nil(t, none)
		}

		_, cmd = m.Update(cmd())
		frame := fmt.Sprint(cmd())
		assert.Contains(t, frame, "\x1b[3;23H")
		assert.Contains(t, frame, "\x1b[38;23H")
	})
}

func TestEncoreColors(t *testing.T) {
	t.Parallel()

	tcs := map[string]struct {
		term    string
		profile colorprofile.Profile
		want    string
	}{
		"24-bit":             {term: "xterm-256color", profile: colorprofile.TrueColor, want: "[38;2;"},
		"256":                {term: "xterm-256color", profile: colorprofile.ANSI256, want: "[38;5;"},
		"tmux reports fewer": {term: "tmux-256color", profile: colorprofile.ANSI256, want: "[38;2;"},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := start(t, 120, 36)
			m.Update(tea.EnvMsg{"TERM=" + tc.term})
			m.Update(tea.ColorProfileMsg{Profile: tc.profile})
			press(m, ":", "rr", "enter")

			_, cmd := m.Update(encoreTick{at: time.Now(), run: m.encore.run})
			raw, ok := cmd().(tea.RawMsg)
			require.True(t, ok)
			assert.Contains(t, fmt.Sprint(raw.Msg), tc.want)
		})
	}
}

func TestEncoreRefuses(t *testing.T) {
	t.Parallel()

	refuses := func(m *model, want string) {
		t.Helper()
		press(m, ":", "rr", "enter")
		assert.Nil(t, m.encore)
		assert.True(t, m.flashBad)
		assert.Contains(t, m.flash, want)
	}

	refuses(start(t, 60, 20), "64 by 24")

	m := start(t, 120, 36)
	m.Update(tea.ColorProfileMsg{Profile: colorprofile.ANSI})
	refuses(m, "256 colors")

	// The sessions share the limit.
	m = start(t, 120, 36)
	other := start(t, 120, 36)
	other.encores = m.encores

	for range encoreBurst {
		press(other, ":", "rr", "enter", "esc")
	}

	refuses(m, "Try again")
}

func TestEncoreIsHidden(t *testing.T) {
	t.Parallel()

	assert.Empty(t, complete(encoreName))
	assert.NotEqual(t, encoreName, complete(encoreName[:1]))
}

func BenchmarkEncore(b *testing.B) {
	site, err := loadSite()
	require.NoError(b, err)

	m := newModel(site, newLibrary(), today)
	resize(m, 120, 36)
	press(m, ":", "rr", "enter")

	c := m.encore.player.Clip()
	bytes := 0

	b.ReportAllocs()

	for b.Loop() {
		press(m, "esc")

		m.encores = newEncores()
		press(m, ":", "rr", "enter")

		at := time.Now()
		for n := range c.FrameAt(c.Length()) {
			_, cmd := m.Update(encoreTick{at: at.Add(c.Start(n)), run: m.encore.run})
			raw, ok := cmd().(tea.RawMsg)
			require.True(b, ok)

			bytes += len(fmt.Sprint(raw.Msg))

			m.View()
		}
	}

	b.ReportMetric(float64(bytes)/float64(b.N)/1e6, "MB/play")
}
