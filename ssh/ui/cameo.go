package ui

import (
	"time"

	"github.com/charmbracelet/colorprofile"

	tea "charm.land/bubbletea/v2"

	"github.com/MacroPower/macropower.github.io/ssh/visitor"
)

const (
	// CameoUser is the login name that gets only the clip. Like [encoreName],
	// it is a secret, so the help and the docs for visitors do not name it.
	cameoUser = "rick"

	// CameoWait is how long the session waits for a terminal to report 24-bit
	// color or a size, before it refuses to play the clip.
	cameoWait = time.Second
)

// cameo is a session that plays the clip one time and ends. It never shows the
// app, but it uses the [model] to play the clip.
//
// Create instances with [newCameo].
type cameo struct {
	*model

	refusal string // why the clip did not play
	env     bool   // whether the environment arrived
	over    bool
}

// cameoDue arrives after cameoWait.
type cameoDue struct{}

// wantsCameo reports whether v logged in with exactly [cameoUser].
func wantsCameo(v visitor.Facts) bool { return v.User == cameoUser && !v.UserChanged }

func newCameo(m *model) *cameo {
	// The model assumes 24-bit color until it gets the profile.
	m.setProfile(colorprofile.Unknown)

	return &cameo{model: m}
}

// Refusal returns why the clip did not play, or "" when it played or when the
// visitor quit before it started.
func (c *cameo) Refusal() string { return c.refusal }

// Init implements [tea.Model].
func (c *cameo) Init() tea.Cmd {
	return tea.Tick(cameoWait, func(time.Time) tea.Msg { return cameoDue{} })
}

// Update implements [tea.Model].
func (c *cameo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := c.handle(msg)

	return c, cmd
}

// View implements [tea.Model].
func (c *cameo) View() tea.View { return c.blank() }

func (c *cameo) handle(msg tea.Msg) tea.Cmd {
	if c.over {
		return nil
	}

	// The model must not get these events, because it answers Ctrl+C during the
	// clip with a quit that does not wait as [cameo.end] does.
	switch msg.(type) {
	case tea.KeyPressMsg, tea.MouseClickMsg:
		return c.end()
	}

	if c.encore != nil {
		_, cmd := c.model.Update(msg)
		if c.encore == nil {
			return c.end()
		}

		return cmd
	}

	switch msg.(type) {
	case cameoDue:
		return c.play()
	case tea.EnvMsg:
		c.env = true
	}

	c.model.Update(msg)

	// Bubble Tea sends the environment, the size, and the profile in any order.
	if c.env && c.w > 0 && c.profile >= colorprofile.ANSI256 {
		return c.play()
	}

	return nil
}

// play starts the clip, or ends the session when the clip cannot play.
func (c *cameo) play() tea.Cmd {
	cmd := c.playEncore()
	if c.encore == nil {
		c.refusal = c.flash

		return c.end()
	}

	return cmd
}

// end quits after encoreDelay. At a quit, Bubble Tea leaves the alternate screen
// before it writes the output that it still holds. Without the delay, the last
// frame of the clip can therefore land on the normal screen of the visitor.
func (c *cameo) end() tea.Cmd {
	c.over = true

	return tea.Tick(encoreDelay, func(time.Time) tea.Msg { return tea.Quit() })
}
