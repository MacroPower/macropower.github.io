package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	tea "charm.land/bubbletea/v2"
)

func TestComplete(t *testing.T) {
	t.Parallel()

	tcs := map[string]struct{ completed, resolved string }{
		"":     {"", ""},
		"p":    {"posts", "posts"},
		"po":   {"posts", "posts"},
		"pod":  {"pods", "pods"},
		"pr":   {"projects", "projects"},
		"proj": {"projects", "projects"},
		"ro":   {"roles", "cv"},
		"ab":   {"about", "cv"},
		"h":    {"help", "help"},
		"hel":  {"help", "help"},
		"helm": {"helm", "helm"},
		"q":    {"quit", "quit"},
		"CV":   {"cv", "cv"},
		"ho":   {"home", "home"},
		"e":    {"events", "events"},
		"ev":   {"events", "events"},
		"em":   {"email", "links"},
		"ed":   {"edit", "edit"},
		"d":    {"delete", "delete"},
		"s":    {"sponsors", "sponsors"},
		"sc":   {"scale", "scale"},
		"a":    {"aliases", "aliases"},
		"Q":    {"quit", "quit"},
		"q!":   {"q!", "quit"},
		"x":    {"", ""},
		"1":    {"", ""},
	}
	for in, tc := range tcs {
		t.Run(in, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.completed, complete(in))
			assert.Equal(t, tc.resolved, resolve(in))
		})
	}
}

// The bar promises the command that enter runs.
func TestCompletionIsWhatRuns(t *testing.T) {
	t.Parallel()

	for _, c := range commands {
		for _, name := range c.names {
			assert.Equal(t, c.names[0], resolve(name), name)

			for i := 1; i <= len(name); i++ {
				full := complete(name[:i])
				assert.Contains(t, full, name[:i])
				assert.Equal(t, resolve(name[:i]), resolve(full), name[:i])
			}
		}
	}
}

func TestPrintable(t *testing.T) {
	t.Parallel()

	m := start(t, 80, 24)
	press(m, "1", "/")
	m.Update(tea.PasteMsg{Content: "a\u009b31m\x1b[b\u202ec\td\n\u200b é 👩\u200d💻"})
	assert.Equal(t, "a31m[bcd é 👩\u200d💻", m.bar.input)
}

func TestCommandBar(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	press(m, "1", ":")

	row := func() string { return screenLines(m)[8] }
	assert.Regexp(t, `^│ > +│$`, row())
	assert.Equal(t, 4, m.View().Cursor.X)
	assert.Equal(t, 8, m.View().Cursor.Y)

	press(m, "p")
	assert.Regexp(t, `^│ > posts +│$`, row())
	assert.Equal(t, 5, m.View().Cursor.X)

	press(m, "r")
	assert.Regexp(t, `^│ > projects +│$`, row())
	press(m, "tab")
	assert.Equal(t, "projects", m.bar.input)
	press(m, "enter")
	assert.Equal(t, []string{"home", "projects"}, crumbs(m))
	assert.Nil(t, m.bar)
}

func TestCommands(t *testing.T) {
	t.Parallel()

	tcs := map[string]struct {
		want   []string
		filter string
	}{
		"posts":          {want: []string{"home", "posts"}},
		"posts homelab":  {want: []string{"home", "posts"}, filter: "homelab"},
		"po /nix":        {want: []string{"home", "posts"}, filter: "nix"},
		" links ":        {want: []string{"home", "links"}},
		"SP":             {want: []string{"home", "sponsors"}},
		"resume":         {want: []string{"home", "cv"}},
		"pods":           {want: []string{"home", "pods"}},
		"pod coredns":    {want: []string{"home", "pods"}, filter: "coredns"},
		"events":         {want: []string{"home", "events"}},
		"ev promoted":    {want: []string{"home", "events"}, filter: "promoted"},
		"home":           {want: []string{"home"}},
		"help":           {want: []string{"home", "cv", "help"}},
		"aliases":        {want: []string{"home", "cv", "aliases"}},
		"":               {want: []string{"home", "cv"}},
		"nothing at all": {want: []string{"home", "cv"}},
	}
	for in, tc := range tcs {
		t.Run(in, func(t *testing.T) {
			t.Parallel()

			m := start(t, 80, 24)
			press(m, "3", ":")
			m.Update(tea.PasteMsg{Content: in + "\n"})
			press(m, "enter")
			assert.Equal(t, tc.want, crumbs(m))
			assert.Nil(t, m.bar)

			if tb, ok := m.top().(*table); ok {
				assert.Equal(t, tc.filter, tb.filter)
			}
		})
	}

	m := start(t, 80, 24)
	press(m, ":", "projects", "space", "kube", "enter")
	assert.Equal(t, "Viewing 3 projects", m.flash, "the message counts the rows that show")
	press(m, ":", "nope", "enter")
	assert.True(t, m.flashBad)
	assert.Contains(t, m.flash, "nope is not a command")
	assert.True(t, quits(press(m, ":", "exit", "enter")))
}

func TestBarEditing(t *testing.T) {
	t.Parallel()

	m := start(t, 80, 24)
	press(m, ":", "posts", "space", "nix")
	press(m, "ctrl+w")
	assert.Equal(t, "posts ", m.bar.input)
	press(m, "backspace", "backspace")
	assert.Equal(t, "post", m.bar.input)
	press(m, "esc")
	assert.Nil(t, m.bar)

	press(m, ":", "backspace")
	assert.Nil(t, m.bar, "backspace closes an empty bar")

	press(m, ":")

	for range maxInput {
		press(m, "ab")
	}

	assert.Len(t, m.bar.input, maxInput)
	resize(m, 60, 20)
	fits(t, m, "a long text")

	// The letter K has an upper case form of three bytes.
	press(m, "esc", ":")
	m.Update(tea.PasteMsg{Content: "lin\u212a"})
	assert.NotPanics(t, func() { m.View() })
}

func TestFilterBar(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	press(m, "1", "/", "homelab")

	posts := topAs[*table](t, m)
	assert.Len(t, posts.visible(), 3, "the filter applies as you type")

	ls := screenLines(m)
	assert.Regexp(t, `^│ / homelab +│$`, ls[8])
	assert.Contains(t, ls[10], " posts(all)[3] </homelab> ")

	press(m, "down")
	assert.Equal(t, 1, posts.cursor, "the arrows move while the bar is open")
	press(m, "enter")
	assert.Len(t, posts.visible(), 3)
	press(m, "/")
	assert.Equal(t, "homelab", m.bar.input, "the bar opens with the filter")
	press(m, "esc")
	assert.Len(t, posts.visible(), 7)

	press(m, "/", "!homelab", "enter")
	assert.Len(t, posts.visible(), 4)
}

func TestAliases(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	press(m, "1", "ctrl+a")
	require.Equal(t, []string{"home", "posts", "aliases"}, crumbs(m))

	text := ""
	for _, l := range screenLines(m) {
		text += l + "\n"
	}

	for _, c := range commands {
		for _, n := range c.names {
			assert.Contains(t, text, n)
		}
	}

	assert.Regexp(t, `│ sponsors +<5> +sp, sponsor +GitHub sponsors`, text)
	assert.Regexp(t, `│ events +ev, event, timeline +Timeline of the site`, text, "events has no key")

	press(m, "ctrl+a")
	assert.Equal(t, []string{"home", "posts"}, crumbs(m), "ctrl-a leaves the list")

	press(m, ":", "ctrl+a", "/", "stars", "esc", "/", "GitHub", "enter", "down", "enter")
	assert.Equal(t, []string{"home", "sponsors"}, crumbs(m))

	press(m, "ctrl+a", "end")
	assert.True(t, quits(press(m, "enter")), "the last command quits")
}
