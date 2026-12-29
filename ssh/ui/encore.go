package ui

import (
	"bytes"
	"slices"
	"sync"
	"time"

	"github.com/charmbracelet/colorprofile"
	"golang.org/x/time/rate"

	_ "embed"

	tea "charm.land/bubbletea/v2"

	"github.com/MacroPower/macropower.github.io/ssh/clip"
)

const (
	// EncoreName starts the clip in the command bar. It is not in [commands],
	// so neither the completion nor the list of aliases shows it.
	encoreName = "rr"

	// EncoreEvery and encoreBurst limit how often all visitors together can
	// start the clip, because one play sends several megabytes.
	encoreEvery = 5 * time.Minute
	encoreBurst = 5

	// EncoreDelay is the time that Bubble Tea gets to clear the screen before
	// the clip draws on it, and to write the last frame before the session
	// ends.
	encoreDelay = 100 * time.Millisecond
)

var (
	//go:embed encore.bin
	encoreFile []byte

	// EncoreClips are the sizes of the clip, from the largest. Sessions share
	// them.
	encoreClips = sync.OnceValues(func() ([]*clip.Clip, error) { return clip.Read(bytes.NewReader(encoreFile)) })

	// EncoreNotes are the times in the clip when the terminal bell rings, in
	// order. The clip starts on "give", so the "never gonna" before it has no
	// bells.
	//
	// The times are an estimate and not a measurement of the sound. They put
	// "give" at the start and count sixteenth notes of 132.7 ms, which is 113
	// beats per minute. The mouth in the frames of the clip agrees with them to
	// about one frame. Change them by ear.
	encoreNotes = []time.Duration{
		0 * time.Millisecond,    // give
		398 * time.Millisecond,  // you
		796 * time.Millisecond,  // up
		1593 * time.Millisecond, // ne-
		1726 * time.Millisecond, // -ver
		1858 * time.Millisecond, // gon-
		1991 * time.Millisecond, // -na
		2124 * time.Millisecond, // let
		2522 * time.Millisecond, // you
		2920 * time.Millisecond, // down
	}
)

func newEncores() *rate.Limiter { return rate.NewLimiter(rate.Every(encoreEvery), encoreBurst) }

// encore is a clip that plays one time in place of the app. The clip writes to
// the terminal itself, because the renderer of Bubble Tea takes far more CPU
// time for a screen that changes everywhere.
type encore struct {
	player *clip.Player
	began  time.Time // when the first frame showed
	run    int       // changes when the clip has to draw the whole screen again
	rung   int       // how many of the encoreNotes are in the past
	over   bool      // whether the session is about to end
}

// encoreTick arrives when the next frame or the next note is due.
type encoreTick struct {
	at  time.Time
	run int
}

// encoreFrame is a drawn frame, a bell, or both. It returns to the app after
// Bubble Tea takes it, and only then does the app plan the next one. So a slow
// connection skips frames instead of collecting them.
type encoreFrame struct {
	codes string
	run   int
}

// String returns what the terminal gets.
func (f encoreFrame) String() string { return f.codes }

// playEncore starts the clip in the largest size that fits.
func (m *model) playEncore() tea.Cmd {
	if m.profile < colorprofile.ANSI256 {
		return m.complain("That needs a terminal with 256 colors.")
	}

	clips, err := encoreClips()
	if err != nil {
		return m.complain("That does not work right now.")
	}

	i := slices.IndexFunc(clips, m.holds)
	if i < 0 {
		least := clips[len(clips)-1]

		return m.complain("That needs a window of %d by %d.", least.Cols, least.Rows)
	}

	if !m.encores.Allow() {
		return m.complain("The band takes a break. Try again in a few minutes.")
	}

	m.encore, m.flash = &encore{player: clip.NewPlayer(clips[i])}, ""

	return m.encore.restart()
}

func (m *model) holds(c *clip.Clip) bool { return c.Cols <= m.w && c.Rows <= m.h }

// restart draws the whole screen again after Bubble Tea clears it. The clip
// does not wait for it.
func (e *encore) restart() tea.Cmd {
	e.run++
	e.player.Redraw()

	return e.wait(encoreDelay)
}

func (e *encore) wait(d time.Duration) tea.Cmd {
	run := e.run

	return tea.Tick(d, func(at time.Time) tea.Msg { return encoreTick{at: at, run: run} })
}

// ring returns the code of one bell when a note became due after the last call,
// and "" otherwise. A slow connection can skip several notes, and they get one
// bell together.
func (e *encore) ring(played time.Duration) string {
	before := e.rung
	for e.rung < len(encoreNotes) && encoreNotes[e.rung] <= played {
		e.rung++
	}

	if e.rung == before {
		return ""
	}

	return "\a"
}

// next returns when the frame or the note after played is due. A note does not
// wait for a frame, because a delay of up to one frame changes the rhythm.
func (e *encore) next(played time.Duration) time.Duration {
	c := e.player.Clip()
	due := c.Start(c.FrameAt(played) + 1)

	if e.rung < len(encoreNotes) {
		due = min(due, encoreNotes[e.rung])
	}

	return due
}

func (m *model) stopEncore() tea.Cmd {
	m.encore = nil

	return tea.ClearScreen
}

// quitEncore quits after encoreDelay. At a quit, Bubble Tea leaves the alternate
// screen before it writes the output that it still holds. Without the delay, the
// last frame of the clip can therefore land on the normal screen of the visitor.
// The caller must not draw another frame.
func quitEncore() tea.Cmd {
	return tea.Tick(encoreDelay, func(time.Time) tea.Msg { return tea.Quit() })
}

// handleEncore handles every event while the clip plays. Any key or click ends
// it, and Ctrl+C also ends the session.
func (m *model) handleEncore(msg tea.Msg) tea.Cmd {
	e := m.encore
	c := e.player.Clip()

	if e.over {
		return nil
	}

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if keyName(msg) == "ctrl+c" {
			e.over = true

			return quitEncore()
		}

		return m.stopEncore()

	case tea.MouseClickMsg:
		return m.stopEncore()

	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		if !m.holds(c) {
			return m.stopEncore()
		}

		return e.restart()

	case tea.ColorProfileMsg:
		m.setProfile(msg.Profile)

		return e.restart()

	case encoreTick:
		if msg.run != e.run {
			return nil
		}

		if e.began.IsZero() {
			e.began = msg.at
		}

		played := msg.at.Sub(e.began)
		if played >= c.Length() {
			return m.stopEncore()
		}

		e.player.Seek(c.FrameAt(played))

		// Tmux takes 24-bit color from every app and reduces it when its own
		// terminal has less, but it does not answer whether that is so.
		few := m.profile < colorprofile.TrueColor && !m.tmux
		codes := e.player.Paint((m.w-c.Cols)/2, (m.h-c.Rows)/2, few)

		return tea.Raw(encoreFrame{codes: e.ring(played) + codes, run: e.run})

	case tea.RawMsg:
		if f, ok := msg.Msg.(encoreFrame); ok && f.run == e.run {
			return e.wait(time.Until(e.began.Add(e.next(time.Since(e.began)))))
		}
	}

	return nil
}
