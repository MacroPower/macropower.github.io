package ui

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	tea "charm.land/bubbletea/v2"
)

func TestReadsProgress(t *testing.T) {
	t.Parallel()

	tcs := map[string]bool{
		"ghostty 1.2.0":                  true,
		"ghostty 1.4.0-dev+0a1b2c3":      true,
		"ghostty 1.1.3":                  false,
		"iTerm2 3.6.6":                   true,
		"iTerm2 3.10.0":                  true,
		"iTerm2 3.6.5":                   false,
		"iTerm2 3.6":                     false,
		"WezTerm 20250210-000000-abc":    true,
		"WezTerm 20240203-110809-5046fc": false,
		"kitty(0.39.0)":                  true,
		"kitty(0.38.1)":                  false,
		"VTE(8000)":                      false, // It ignores a sequence that ends with BEL.
		"Konsole 26.04.0":                true,
		"Konsole 25.12.3":                false,
		"mintty 3.8.4":                   true,
		"tmux 3.7b":                      true,
		"tmux next-3.9":                  true,
		"tmux 3.6b":                      false,
		"xterm.js(6.1.0-beta.1)":         true,
		"XTerm(414)":                     false,
		"foot(1.28.0)":                   false,
		"ghostty":                        false,
		"ghostty ":                       false,
		"ghostty 99999999999999999999.2": false,
		"":                               false,
	}
	for reply, want := range tcs {
		assert.Equal(t, want, readsProgress(reply), "%q", reply)
	}
}

func TestProgressBar(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	m.Update(tea.TerminalVersionMsg{Name: "ghostty 1.2.0"})
	assert.Nil(t, m.View().ProgressBar)

	press(m, "1", "enter")

	// The bar and the edge of the frame show the same number.
	shows := func() int {
		t.Helper()

		bar := m.View().ProgressBar
		require.NotNil(t, bar)
		assert.Equal(t, tea.ProgressBarDefault, bar.State)
		assert.Contains(t, strings.Join(screenLines(m), "\n"), fmt.Sprintf(" %d%% ", bar.Value))

		return bar.Value
	}

	first := shows()
	assert.Less(t, first, 50)
	press(m, "space")

	second := shows()
	assert.Greater(t, second, first)

	// A screen on top of the post does not close it.
	for _, k := range []string{"?", "s", "d"} {
		press(m, k)

		bar := m.View().ProgressBar
		require.NotNil(t, bar, k)
		assert.Equal(t, second, bar.Value, k)
		press(m, "esc")
	}

	press(m, "end")
	assert.Equal(t, 100, shows())

	press(m, "esc")
	assert.Nil(t, m.View().ProgressBar, "it clears when the post closes")
}

func TestProgressBarOnlyOnTextsThatScroll(t *testing.T) {
	t.Parallel()

	for _, size := range []tea.WindowSizeMsg{{Width: 120, Height: 36}, {Width: 120, Height: 5000}} {
		m := start(t, size.Width, size.Height)
		m.Update(tea.TerminalVersionMsg{Name: "ghostty 1.2.0"})

		for _, keys := range [][]string{{"1"}, {"1", "d"}, {"1", "y"}, {"?"}} {
			press(m, "0")
			press(m, keys...)
			assert.Nil(t, m.View().ProgressBar, "%v at %d rows", keys, size.Height)
		}

		press(m, "1", "enter")
		assert.Equal(t, size.Height > 1000, m.View().ProgressBar == nil, "a post at %d rows", size.Height)
	}
}

func TestProgressBarNeedsSupport(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	press(m, "1", "enter")
	assert.Nil(t, m.View().ProgressBar, "before the terminal answers")

	m.Update(tea.TerminalVersionMsg{Name: "WezTerm 20240203-110809-5046fc22"})
	assert.Nil(t, m.View().ProgressBar, "in a terminal that shows a notification instead")
}

// The terminal answers only one time, and on a slow connection the answer can
// arrive after the clip starts.
func TestTerminalVersionDuringClip(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	press(m, ":rr", "enter")
	require.NotNil(t, m.encore)

	run := m.encore.run
	m.Update(tea.TerminalVersionMsg{Name: "ghostty 1.2.0"})
	require.NotNil(t, m.encore)
	assert.Equal(t, run, m.encore.run, "it does not restart the clip")

	press(m, "x")
	require.Nil(t, m.encore)

	press(m, "1", "enter")
	assert.NotNil(t, m.View().ProgressBar)
}

// The app asks for the name of the terminal, and quitting from a post clears
// the progress.
func TestQuitClearsTheProgressBar(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	press(m, "1", "enter")

	set := ansi.SetProgressBar(int(100 * topAs[*reader](t, m).seen()))

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	in, keys := io.Pipe()
	t.Cleanup(func() { assert.NoError(t, in.Close()) })

	term := &terminal{in: keys, answers: map[string]string{
		ansi.RequestNameVersion: "\x1bP>|ghostty 1.2.0\x1b\\",
		set:                     "q",
	}}

	_, err := tea.NewProgram(m, tea.WithContext(ctx), tea.WithInput(in), tea.WithOutput(term),
		tea.WithWindowSize(120, 36), tea.WithEnvironment([]string{"TERM=xterm-ghostty"}),
		tea.WithoutSignalHandler()).Run()
	require.NoError(t, err)

	_, after, ok := strings.Cut(term.out.String(), set)
	require.True(t, ok, "%q", term.out.String())
	assert.Contains(t, after, ansi.ResetProgressBar)
}

// terminal types the answer to each text the first time that the text arrives.
type terminal struct {
	in      io.Writer
	answers map[string]string
	out     bytes.Buffer
	mu      sync.Mutex
}

func (t *terminal) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	for text, answer := range t.answers {
		if bytes.Contains(p, []byte(text)) {
			delete(t.answers, text)

			//nolint:errcheck // The test fails without the answer.
			go func() { _, _ = io.WriteString(t.in, answer) }()
		}
	}

	return t.out.Write(p) //nolint:wrapcheck // A pass-through wrapper.
}
