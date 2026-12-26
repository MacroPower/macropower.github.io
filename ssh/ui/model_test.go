package ui

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	tea "charm.land/bubbletea/v2"

	"github.com/MacroPower/macropower.github.io/ssh/content"
)

var (
	// LoadSite reads the real site. The tests share it, as sessions do.
	loadSite = sync.OnceValues(func() (*content.Site, error) { return content.Load(os.DirFS("../..")) })

	// Today is a fixed time after the posts, so that ages do not depend on the clock.
	today = time.Date(2026, time.December, 24, 0, 0, 0, 0, time.UTC)

	// ShortPost opens a post that renders fast and has sections.
	shortPost = []string{"1", "down", "down", "down", "enter"}

	specialKeys = map[string]tea.Key{
		"enter":     {Code: tea.KeyEnter},
		"esc":       {Code: tea.KeyEscape},
		"tab":       {Code: tea.KeyTab},
		"shift+tab": {Code: tea.KeyTab, Mod: tea.ModShift},
		"ctrl+a":    {Code: 'a', Mod: tea.ModCtrl},
		"ctrl+c":    {Code: 'c', Mod: tea.ModCtrl},
		"ctrl+d":    {Code: 'd', Mod: tea.ModCtrl},
		"ctrl+k":    {Code: 'k', Mod: tea.ModCtrl},
		"ctrl+l":    {Code: 'l', Mod: tea.ModCtrl},
		"ctrl+u":    {Code: 'u', Mod: tea.ModCtrl},
		"ctrl+w":    {Code: 'w', Mod: tea.ModCtrl},
		"shift+n":   {Code: 'n', Mod: tea.ModShift},
		"shift+a":   {Code: 'a', Mod: tea.ModShift},
		"up": {
			Code: tea.KeyUp,
		},
		"down":      {Code: tea.KeyDown},
		"left":      {Code: tea.KeyLeft},
		"right":     {Code: tea.KeyRight},
		"space":     {Code: tea.KeySpace, Text: " "},
		"backspace": {Code: tea.KeyBackspace},
		"end":       {Code: tea.KeyEnd},
		"pgup":      {Code: tea.KeyPgUp},
		"pgdown":    {Code: tea.KeyPgDown},
	}
)

func start(t *testing.T, w, h int) *model {
	t.Helper()

	site, err := loadSite()
	require.NoError(t, err)

	m := newModel(site, newLibrary(), today)
	resize(m, w, h)

	return m
}

// topAs returns the top screen of m, which must be a T.
func topAs[T screen](t *testing.T, m *model) T {
	t.Helper()

	s, ok := m.top().(T)
	require.True(t, ok, "the top screen is a %T", m.top())

	return s
}

func resize(m *model, w, h int) { m.Update(tea.WindowSizeMsg{Width: w, Height: h}) }

// press sends keys, and returns the command of the last one. An unknown name is
// typed letter by letter.
func press(m *model, keys ...string) tea.Cmd {
	var cmd tea.Cmd

	for _, k := range keys {
		if key, ok := specialKeys[k]; ok {
			_, cmd = m.Update(tea.KeyPressMsg(key))

			continue
		}

		for _, r := range k {
			_, cmd = m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
		}
	}

	return cmd
}

func screenLines(m *model) []string {
	ls := strings.Split(m.View().Content, "\n")
	for i := range ls {
		ls[i] = plainText(ls[i])
	}

	return ls
}

func crumbs(m *model) []string {
	out := make([]string, len(m.stack))
	for i, s := range m.stack {
		out[i] = s.crumb()
	}

	return out
}

func quits(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}

	_, ok := cmd().(tea.QuitMsg)

	return ok
}

// fits checks that the screen fills the window, that frames are closed, and
// that the number keys show.
func fits(t *testing.T, m *model, at string) {
	t.Helper()

	v := m.View()

	ls := strings.Split(v.Content, "\n")
	if len(ls) != m.h {
		t.Errorf("%s: %d lines in %d rows", at, len(ls), m.h)
	}

	for i, l := range ls {
		if n := width(l); n > m.w {
			t.Errorf("%s: row %d has %d columns of %d: %q", at, i, n, m.w, plainText(l))
		}

		if i < m.bodyY()-m.barH() || i >= m.h-m.footerH() {
			continue
		}

		p := []rune(plainText(l))
		if width(string(p)) != m.w || !strings.ContainsRune("┌│└", p[0]) || !strings.ContainsRune("┐│┘", p[len(p)-1]) {
			t.Errorf("%s: row %d is not framed: %q", at, i, string(p))
		}
	}

	header := plainText(strings.Join(ls[:m.headerH()], "\n"))
	for i, name := range views {
		if !strings.Contains(header, strconv.Itoa(i)+" "+name) &&
			!strings.Contains(header, fmt.Sprintf("<%d> %s", i, name)) {
			t.Errorf("%s: no key for %s", at, name)
		}
	}

	if m.bar != nil && v.Cursor == nil {
		t.Errorf("%s: no cursor in the bar", at)
	}
}

func TestEveryScreenFits(t *testing.T) {
	t.Parallel()

	// Rendering a post is slow with the race detector, so these sizes open all
	// posts and the others only some.
	posts := [][2]int{{60, 20}, {80, 24}, {120, 36}}
	sizes := [][2]int{
		{60, 20},
		{67, 50},
		{76, 28},
		{80, 24},
		{82, 31},
		{93, 30},
		{99, 60},
		{100, 20},
		{111, 31},
		{120, 36},
		{160, 50},
		{300, 90},
	}

	for _, s := range sizes {
		t.Run(fmt.Sprintf("%dx%d", s[0], s[1]), func(t *testing.T) {
			t.Parallel()

			m := start(t, s[0], s[1])
			walk(t, m, slices.Contains(posts, s), func(at string) { fits(t, m, at) })
		})
	}
}

// walk visits every kind of screen, and calls see on each of them. It opens
// every fourth row of the tables, and every post when posts is true.
func walk(t *testing.T, m *model, posts bool, see func(at string)) {
	t.Helper()

	see("home")

	for range m.home.panels {
		press(m, "tab")
		see("home " + m.home.focused().view)
		press(m, "end")
		see("home end")
		press(m, ":")
		see("home command")
		press(m, "esc")
	}

	press(m, "1", "enter", "s", "?", "ctrl+a")
	see("the deepest stack")
	press(m, "0")

	for _, k := range []string{"?", "ctrl+a"} {
		press(m, k)
		see(k)
		press(m, "/", "s")
		see(k + " filter")
		press(m, "esc", "end")
		see(k + " end")
		press(m, "esc")
	}

	for _, view := range append(slices.Clone(views[1:]), "events", podsView, secretsView) {
		press(m, ":", view, "enter")

		for j := range topAs[*table](t, m).rows {
			see(fmt.Sprint(view, j))

			if j%4 > 0 && (view != "posts" || !posts) {
				press(m, "down")

				continue
			}

			for _, k := range []string{"enter", "d", "y", "x", "ctrl+k"} {
				depth := len(m.stack)
				press(m, k)

				at := fmt.Sprint(view, j, k)
				see(at)

				if r, ok := m.top().(*reader); ok {
					for r.top < r.limit() {
						press(m, "space")
						see(at + " " + strconv.Itoa(r.top))
					}

					press(m, "s")
					see(at + " sections")
				}

				m.stack = m.stack[:min(depth, len(m.stack))]
			}

			press(m, "down")
		}

		for k := range strings.SplitSeq("NSAWLFUTD", "") {
			press(m, k)
			see(view + " sorted by " + k)
		}

		for _, k := range []string{"/", "o", "zzzz", "enter", "esc", ":", "pr", "zzzz", "enter"} {
			press(m, k)
			see(view + " bar " + k)
		}
	}

	press(m, "0")
}

func TestSmallWindow(t *testing.T) {
	t.Parallel()

	for _, s := range [][2]int{{59, 20}, {100, 19}, {20, 5}, {3, 3}, {1, 1}, {0, 0}} {
		t.Run(fmt.Sprintf("%dx%d", s[0], s[1]), func(t *testing.T) {
			t.Parallel()

			m := start(t, 100, 30)
			press(m, "1", "enter")
			resize(m, s[0], s[1])

			ls := screenLines(m)
			assert.LessOrEqual(t, len(ls), max(1, s[1]))

			for _, l := range ls {
				assert.LessOrEqual(t, width(l), s[0])
			}

			// A hidden screen does not take keys or clicks.
			press(m, "tab", "?", "2")
			m.Update(tea.MouseClickMsg{X: 1, Y: 1, Button: tea.MouseLeft})
			m.Update(tea.MouseWheelMsg{X: 1, Y: 1, Button: tea.MouseWheelDown})
			assert.True(t, quits(press(m, "q")))

			resize(m, minWidth, minHeight)
			fits(t, m, "back")
			assert.Equal(t, []string{"home", "posts", "nix-everything"}, crumbs(m))
			assert.Zero(t, topAs[*reader](t, m).top)
		})
	}
}

func TestNumberKeys(t *testing.T) {
	t.Parallel()

	from := map[string][]string{
		"home":        nil,
		"table":       {"2"},
		"filtered":    {"2", "/", "kat", "enter"},
		"reading":     shortPost,
		"sections":    append(slices.Clone(shortPost), "s"),
		"describe":    {"4", "d"},
		"yaml":        {"5", "y"},
		"help":        {"?"},
		"aliases":     {"ctrl+a"},
		"command bar": {"1", ":"},
	}
	for name, keys := range from {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			for i, view := range views {
				m := start(t, 80, 24)
				press(m, keys...)
				press(m, strconv.Itoa(i))
				fits(t, m, view)
				assert.Nil(t, m.bar)

				want := []string{"home"}
				if i > 0 {
					want = append(want, view)
				}

				assert.Equal(t, want, crumbs(m))
			}
		})
	}
}

func TestNumbersInAFilter(t *testing.T) {
	t.Parallel()

	m := start(t, 80, 24)
	press(m, "1", "/", "k8s")
	assert.Equal(t, "k8s", topAs[*table](t, m).filter)
	assert.Len(t, topAs[*table](t, m).visible(), 1)
}

func TestBack(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	press(m, "1", "/", "homelab", "enter", "down", "enter", "d")
	assert.Equal(t, []string{"home", "posts", "building-a-twin-itx-cluster", "describe"}, crumbs(m))

	// Describe and YAML replace each other.
	press(m, "y")
	assert.Equal(t, []string{"home", "posts", "building-a-twin-itx-cluster", "yaml"}, crumbs(m))

	press(m, "esc", "esc")
	assert.Equal(t, []string{"home", "posts"}, crumbs(m))

	posts := topAs[*table](t, m)
	assert.Equal(t, 1, posts.cursor)
	assert.Equal(t, "homelab", posts.filter)

	press(m, "esc")
	assert.Empty(t, posts.filter, "the first esc clears the filter")
	assert.Equal(t, []string{"home", "posts"}, crumbs(m))

	press(m, "esc")
	assert.Equal(t, []string{"home"}, crumbs(m))

	press(m, "esc")
	assert.Equal(t, "Press q to quit", m.flash)
}

func TestStackHasALimit(t *testing.T) {
	t.Parallel()

	m := start(t, 60, 20)
	press(m, "1", "enter", "s")

	deepest := []string{"home", "posts", "nix-everything", "sections", "help", "aliases"}
	for range 3 {
		press(m, "?", "ctrl+a")
		assert.Equal(t, deepest, crumbs(m))
	}

	last := screenLines(m)[m.h-1]
	assert.Contains(t, last, "<home>  "+ellipsis+"  <")
	assert.Contains(t, last, "<help>   <aliases>")

	press(m, "?")
	assert.Equal(t, deepest[:5], crumbs(m), "help goes back to the open help")
	press(m, "?")
	assert.Equal(t, deepest[:4], crumbs(m), "a repeat leaves it")

	press(m, ":", "aliases", "enter", ":", "aliases", "enter", ":", "help", "enter", ":", "aliases", "enter")
	assert.Equal(t, []string{"home", "posts", "nix-everything", "sections", "aliases"}, crumbs(m))
	press(m, "/", "this", "enter", "enter", "enter")
	assert.Equal(t, []string{"home", "posts", "nix-everything", "sections", "aliases"}, crumbs(m))
}

func TestCurrentView(t *testing.T) {
	t.Parallel()

	tcs := map[string]struct {
		keys []string
		want string
	}{
		"home":              {nil, "home"},
		"help from home":    {[]string{"?"}, "home"},
		"aliases from home": {[]string{"ctrl+a"}, "home"},
		"sections":          {append(slices.Clone(shortPost), "s"), "posts"},
		"aliases":           {[]string{"3", "ctrl+a"}, "cv"},
		"role from home":    {[]string{"tab", "tab", "enter"}, "cv"},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := start(t, 120, 36)
			press(m, tc.keys...)
			assert.Equal(t, tc.want, m.current())
		})
	}
}

func TestQuit(t *testing.T) {
	t.Parallel()

	for name, keys := range map[string][]string{
		"home": nil, "table": {"1"}, "reading": {"1", "enter"}, "yaml": {"3", "y"}, "help": {"?"}, "aliases": {"ctrl+a"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := start(t, 80, 24)
			press(m, keys...)
			assert.True(t, quits(press(m, "q")))
			assert.True(t, quits(press(m, "ctrl+c")))
		})
	}

	m := start(t, 80, 24)
	press(m, "1", "/")
	assert.False(t, quits(press(m, "q")), "q is text in a bar")
	assert.True(t, quits(press(m, "ctrl+c")))
}

func TestCopy(t *testing.T) {
	t.Parallel()

	tcs := map[string]struct {
		keys []string
		want string
	}{
		"home post":    {[]string{"c"}, "https://jacobcolvin.com/posts/2026/11/nix-everything/"},
		"home project": {[]string{"tab", "c"}, "https://github.com/MacroPower/MacroPower"},
		"home role":    {[]string{"tab", "tab", "c"}, "https://jacobcolvin.com/cv/"},
		"home link":    {[]string{"tab", "tab", "tab", "enter"}, "me@jacobcolvin.com"},
		"home sponsor": {[]string{"shift+tab", "enter"}, "https://github.com/andrew-werdna"},
		"table": {
			[]string{"1", "down", "c"},
			"https://jacobcolvin.com/posts/2025/07/introducing-kat-a-tui-and-rule-based-rendering-engine-for-kubernetes-manifests/",
		},
		"link":     {[]string{"4", "down", "enter"}, "https://github.com/MacroPower"},
		"reading":  {[]string{"1", "enter", "c"}, "https://jacobcolvin.com/posts/2026/11/nix-everything/"},
		"cv":       {[]string{"3", "enter", "c"}, "https://jacobcolvin.com/cv/"},
		"describe": {[]string{"5", "d", "c"}, "https://github.com/andrew-werdna"},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := start(t, 120, 36)
			assert.Equal(t, tc.want, copied(t, press(m, tc.keys...)))
			assert.Contains(t, m.flash, "Copied ")
			assert.Contains(t, screenLines(m)[m.h-1], "Copied ")
		})
	}
}

func TestCopyYAML(t *testing.T) {
	t.Parallel()

	m := start(t, 60, 20)

	for i := range views[1:] {
		press(m, strconv.Itoa(i+1))

		for range topAs[*table](t, m).rows {
			name := m.top().resource().name
			press(m, "y")

			got := copied(t, press(m, "c"))
			assert.Regexp(t, `[^\n]\n$`, got, name)

			var doc struct {
				Metadata struct {
					Name string `yaml:"name"`
				} `yaml:"metadata"`
				Spec struct {
					URL         string `yaml:"url"`
					Description string `yaml:"description"`
				} `yaml:"spec"`
			}

			require.NoError(t, yaml.Unmarshal([]byte(got), &doc), name)
			assert.Equal(t, name, doc.Metadata.Name)

			if p := m.top().resource().project; p != nil {
				assert.Equal(t, p.Description, doc.Spec.Description)
				assert.Equal(t, p.URL, doc.Spec.URL)
			}

			press(m, "esc", "down")
		}
	}
}

// copied runs the first command of a batch, which sets the clipboard.
func copied(t *testing.T, cmd tea.Cmd) string {
	t.Helper()
	require.NotNil(t, cmd)

	batch, ok := cmd().(tea.BatchMsg)
	require.True(t, ok)

	return fmt.Sprint(batch[0]())
}

func TestFlashExpires(t *testing.T) {
	t.Parallel()

	m := start(t, 80, 24)
	press(m, "1")

	first := m.flashID
	press(m, "2")
	m.Update(flashDone(first))
	assert.Equal(t, "Viewing 18 projects", m.flash, "an old timer does not hide a later message")
	m.Update(flashDone(m.flashID))
	assert.Empty(t, m.flash)
}

// click finds text on the screen and clicks its second letter.
func click(t *testing.T, m *model, text string) {
	t.Helper()

	for y, l := range screenLines(m) {
		if before, _, ok := strings.Cut(l, text); ok {
			m.Update(tea.MouseClickMsg{X: width(before) + 1, Y: y, Button: tea.MouseLeft})

			return
		}
	}

	require.Fail(t, "not on the screen", text)
}

func TestMouse(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)

	click(t, m, "Senior SRE, Observability")
	assert.Equal(t, "cv", m.home.focused().view)
	assert.Equal(t, 2, m.home.focused().cursor)

	click(t, m, "Senior SRE, Observability")
	require.Equal(t, []string{"home", "jacob-colvin"}, crumbs(m))

	r := topAs[*reader](t, m)
	assert.Contains(t, r.page.heads[r.section()].Text, "Observability")

	click(t, m, "About")
	assert.Equal(t, 0, r.section())
	m.Update(tea.MouseWheelMsg{X: 5, Y: 5, Button: tea.MouseWheelDown})
	assert.Equal(t, r.page.heads[0].Line+3, r.top)

	click(t, m, "<2>")
	click(t, m, "kclipper")
	assert.Equal(t, "kclipper", m.top().resource().name)
	click(t, m, "LANGUAGE")
	assert.Equal(t, "kclipper", m.top().resource().name, "the cursor follows its row")
	assert.Equal(t, 1, topAs[*table](t, m).sortCol)
	click(t, m, "<y>")
	assert.Equal(t, []string{"home", "projects", "yaml"}, crumbs(m))

	click(t, m, "<home>")
	assert.Equal(t, []string{"home"}, crumbs(m))

	// The wheel scrolls the panel under the pointer.
	m.Update(tea.MouseWheelMsg{X: 100, Y: 10, Button: tea.MouseWheelDown})
	assert.Equal(t, "projects", m.home.focused().view)
	assert.Equal(t, 1, m.home.focused().cursor)

	press(m, "2", "/", "k")
	m.View()
	click(t, m, "<home>")
	assert.Nil(t, m.bar, "a click closes the bar")
	assert.Equal(t, []string{"home"}, crumbs(m))
}

func TestResizeWithABarOpen(t *testing.T) {
	t.Parallel()

	for name, keys := range map[string][]string{
		"command on home": {":", "p"},
		"table filter":    {"2", "/", "k"},
		"text search":     {"1", "enter", "tab", "tab", "/", "docker"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := start(t, 160, 50)
			press(m, keys...)

			input := m.bar.input
			for _, s := range [][2]int{{60, 20}, {120, 36}, {40, 10}, {80, 24}, {200, 60}} {
				resize(m, s[0], s[1])
				m.View()

				if !m.small() {
					fits(t, m, fmt.Sprint(s))
				}

				require.NotNil(t, m.bar)
				assert.Equal(t, input, m.bar.input)
			}

			press(m, "x")
			assert.Equal(t, input+"x", m.bar.input)
			press(m, "esc")
			assert.Nil(t, m.bar)
			fits(t, m, "closed")
		})
	}
}

func TestSessionsShareASite(t *testing.T) {
	t.Parallel()

	site, err := loadSite()
	require.NoError(t, err)

	before, err := json.Marshal(site) //nolint:musttag // The test compares two encodings of one type.
	require.NoError(t, err)

	keys := []string{
		"tab", "end", "enter", "0", "1", "N", "down", "enter", "space", "/", "kat", "enter", "n", "s", "enter", "y",
		"2", "S", "/", "go", "down", "enter", "d", "esc", "esc", "3", "end", "enter", "4", "y", ":", "sp", "enter", "?",
	}

	var wg sync.WaitGroup

	got := make([][]string, 2)
	for i := range got {
		m := start(t, 100, 30)

		wg.Go(func() {
			for _, k := range keys {
				press(m, k)

				got[i] = append(got[i], m.View().Content)
			}
		})
	}

	wg.Wait()

	assert.Equal(t, got[0], got[1])

	after, err := json.Marshal(site) //nolint:musttag // The test compares two encodings of one type.
	require.NoError(t, err)
	assert.JSONEq(t, string(before), string(after))
}

func TestEmptySite(t *testing.T) {
	t.Parallel()

	m := newModel(&content.Site{Host: "jacobcolvin.com"}, newLibrary(), today)
	resize(m, 120, 36)
	fits(t, m, "home")

	for i := range views {
		press(m, "0", "tab", "enter", "c", "end", strconv.Itoa(i))
		fits(t, m, views[i])
		press(m, "enter", "d", "y", "c", "/", "x")
		fits(t, m, views[i]+" filter")
		press(m, "esc")
	}
}

// The server needs the focus of the window for its notice of the idle timeout.
func TestReportsFocus(t *testing.T) {
	t.Parallel()

	m := start(t, 0, 0)
	assert.True(t, m.View().ReportFocus)
	resize(m, 40, 10)
	assert.True(t, m.View().ReportFocus)
	resize(m, 120, 36)
	assert.True(t, m.View().ReportFocus)
	press(m, ":", "rr", "enter")
	require.NotNil(t, m.encore)
	assert.True(t, m.View().ReportFocus, "while the clip plays")
}
