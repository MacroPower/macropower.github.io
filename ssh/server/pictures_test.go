package server_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"

	"github.com/MacroPower/macropower.github.io/ssh/visitor"
)

// pictureRecorder asks how the terminal shows pictures. It sends the answers,
// and closes ended when the server closes it.
type pictureRecorder struct {
	events chan<- string
	ended  chan<- struct{}
}

func (r pictureRecorder) Init() tea.Cmd { return tea.RequestImageSupport }

func (r pictureRecorder) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.ImageSupportMsg:
		r.events <- fmt.Sprintf("%s %dx%d", msg.Protocol, msg.CellWidth, msg.CellHeight)
	case uv.CellSizeEvent, uv.PixelSizeEvent:
		r.events <- "size"
	case tea.KeyPressMsg:
		return r, tea.Quit
	}

	return r, nil
}

func (r pictureRecorder) View() tea.View { return tea.NewView("ready") }

func (r pictureRecorder) Close() error {
	close(r.ended)

	return nil
}

// Bubble Tea allocates the pixels of a picture for the size of a cell that the
// client claims, so that size must not reach it.
func TestPictureCheck(t *testing.T) {
	t.Parallel()

	events, ended := make(chan string, 10), make(chan struct{})
	srv := start(t, func(visitor.Facts) tea.Model { return pictureRecorder{events: events, ended: ended} })
	s := open(t, dial(t, srv.addr))
	s.shows(t, "a=q")
	s.press(t, "\x1bP>|kitty(0.51.1)\x1b\\\x1b_Gi=7577;OK\x1b\\"+
		"\x1b[6;60000;60000t\x1b[4;60000;60000t\x1b[?62;c")
	assert.Equal(t, "Kitty 10x20", <-events)

	s.press(t, "\x1b[6;60000;60000tq")
	assert.Equal(t, 0, s.exit(t))
	require.Empty(t, events)
	assert.NotContains(t, srv.logs.String(), "panic")

	select {
	case <-ended:
	default:
		t.Error("the server did not close the app")
	}
}

// nameRecorder sends each name of the terminal that it gets.
type nameRecorder struct{ names chan<- string }

func (r nameRecorder) Init() tea.Cmd { return nil }

func (r nameRecorder) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.TerminalVersionMsg:
		r.names <- msg.Name
	case tea.KeyPressMsg:
		return r, tea.Quit
	}

	return r, nil
}

func (r nameRecorder) View() tea.View { return tea.NewView("ready") }

// Bubble Tea chooses the protocol of the pictures by the name, so a client must
// not change it.
func TestTerminalKeepsItsName(t *testing.T) {
	t.Parallel()

	const kitty = "kitty(0.51.1)"

	names := make(chan string, 10)
	srv := start(t, func(visitor.Facts) tea.Model { return nameRecorder{names: names} })
	s := open(t, dial(t, srv.addr))
	s.shows(t, "ready")

	// The check for pictures asks for the name again.
	for _, name := range []string{kitty, "WezTerm 1", kitty} {
		s.press(t, "\x1bP>|"+name+"\x1b\\")
	}

	s.press(t, "q")
	s.shows(t, "\x1b[5n")
	s.press(t, "\x1b[0n")
	assert.Equal(t, 0, s.exit(t))
	close(names)

	var got []string

	for name := range names {
		got = append(got, name)
	}

	assert.Equal(t, []string{kitty, kitty}, got)
}

// The check for pictures ends with an answer that comes early. The last answer
// must still not reach the shell of the visitor.
func TestQuitAfterThePictureCheck(t *testing.T) {
	t.Parallel()

	const query, reply = "\x1b[5n", "\x1b[0n"

	tcs := map[string]struct{ early, late string }{
		"the check is over":     {early: "\x1b_Gi=7577;OK\x1b\\\x1b[?62;c"},
		"the check still waits": {late: "\x1b_Gi=7577;OK\x1b\\\x1b[?62;c"},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			events := make(chan string, 10)
			srv := start(t, func(visitor.Facts) tea.Model {
				return pictureRecorder{events: events, ended: make(chan struct{})}
			})
			s := open(t, dial(t, srv.addr))
			s.shows(t, "a=q")

			if tc.early != "" {
				s.press(t, tc.early)
				<-events
			}

			s.press(t, "q")
			s.shows(t, query)
			s.press(t, tc.late)
			time.Sleep(100 * time.Millisecond)
			assert.NotContains(t, srv.logs.String(), "session ended", "it waits for the last answer")

			s.press(t, reply)
			assert.Equal(t, 0, s.exit(t))
		})
	}
}

// After the check for pictures, Bubble Tea asks for the size of a cell with
// every new size of the window. An early quit must wait for those answers too.
func TestQuitAfterAResize(t *testing.T) {
	t.Parallel()

	const size, query, reply = "\x1b[16t", "\x1b[5n", "\x1b[0n"

	events := make(chan string, 10)
	srv := start(t, func(visitor.Facts) tea.Model {
		return pictureRecorder{events: events, ended: make(chan struct{})}
	})
	s := open(t, dial(t, srv.addr))
	s.shows(t, "a=q")
	s.press(t, "\x1bP>|kitty(0.51.1)\x1b\\\x1b_Gi=7577;OK\x1b\\\x1b[?62;c")
	assert.Equal(t, "Kitty 10x20", <-events)

	// Longer than replyWindow, so that only the resize can start a wait.
	time.Sleep(2500 * time.Millisecond)

	asked := strings.Count(s.out.String(), size)

	require.NoError(t, s.WindowChange(30, 90))
	require.Eventually(t, func() bool { return strings.Count(s.out.String(), size) > asked }, wait, 5*time.Millisecond)

	s.press(t, "q")
	s.shows(t, query)
	s.press(t, "\x1b[6;20;10t\x1b[4;600;900t")
	time.Sleep(100 * time.Millisecond)
	assert.NotContains(t, srv.logs.String(), "session ended", "it waits for the last answer")

	s.press(t, reply)
	assert.Equal(t, 0, s.exit(t))
}
