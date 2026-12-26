package ui

import (
	"io"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"unsafe"
	"weak"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
)

func TestTrailLimit(t *testing.T) {
	t.Parallel()

	const rows = 3 * maxHeld

	tcs := map[string]struct {
		row  func(i int) int // the row that changes in screen i
		want int             // the screens that draw every row
	}{
		"one row":  {row: func(int) int { return 5 }, want: 0},
		"each row": {row: func(i int) int { return i % rows }, want: 2},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var trail trail

			screen := strings.Split(strings.Repeat("row\n", rows-1)+"row", "\n")
			whole := 0

			for i := range rows {
				screen[tc.row(i)] = strconv.Itoa(i)
				want := strings.Join(screen, "\n")
				got := trail.limit(want)

				// The cells hold the styles too.
				assert.Equal(t,
					uv.NewStyledString(want).Lines(ansi.WcWidth),
					uv.NewStyledString(got).Lines(ansi.WcWidth))

				if got != want {
					whole++
				}
			}

			assert.Equal(t, tc.want, whole)
		})
	}
}

// typedLine is a line that a visitor types and runs at once.
type typedLine string

// writes sends the text of each write.
type writes chan string

func (w writes) Write(b []byte) (int, error) {
	w <- string(b)

	return len(b), nil
}

// screens is an app that knows which of its screens are still in memory.
type screens struct {
	app *model

	mu   sync.Mutex
	seen []weak.Pointer[byte]
}

func (s *screens) Init() tea.Cmd { return s.app.Init() }

func (s *screens) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if line, ok := msg.(typedLine); ok {
		press(s.app, string(line))

		msg = tea.KeyPressMsg(specialKeys["enter"])
	}

	_, cmd := s.app.Update(msg)

	return s, cmd
}

func (s *screens) View() tea.View {
	s.mu.Lock()
	defer s.mu.Unlock()

	v := s.app.View()
	s.seen = append(s.seen, weak.Make(unsafe.StringData(v.Content)))

	return v
}

// live returns how many screens are in memory.
func (s *screens) live() int {
	runtime.GC()
	s.mu.Lock()
	defer s.mu.Unlock()

	n := 0
	for _, p := range s.seen {
		if p.Value() != nil {
			n++
		}
	}

	return n
}

// Each command adds two rows to the window. Bubble Tea draws only those rows,
// and the cells of the others keep the screens that drew them in memory.
func TestShellKeepsFewScreens(t *testing.T) {
	t.Parallel()

	const commands = 40

	app := &screens{app: startShell(t, 300, 100)}
	input, end := io.Pipe()
	drawn := make(writes, 1000)
	p := tea.NewProgram(app, tea.WithInput(input), tea.WithOutput(drawn),
		tea.WithoutSignalHandler(), tea.WithWindowSize(300, 100))
	done := make(chan error, 1)

	go func() {
		_, err := p.Run()
		done <- err
	}()

	<-drawn

	most := 0

	for i := range commands {
		word := "word-" + strconv.Itoa(i) + "."
		p.Send(typedLine("echo " + word))

		// Bubble Tea can write more than once at the start.
		for !strings.Contains(<-drawn, word) {
		}

		most = max(most, app.live())
	}

	// The program and the app hold the last screens too.
	assert.LessOrEqual(t, most, maxHeld+4)

	p.Quit()
	require.NoError(t, <-done)
	require.NoError(t, end.Close())
}
