package ui

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/MacroPower/macropower.github.io/ssh/visitor"
)

// dialogText is the text of the open dialog on one line.
func dialogText(t *testing.T, m *model) string {
	t.Helper()

	var out []string

	for _, l := range topAs[*dialog](t, m).text(dialogMeasure) {
		out = append(out, strings.Fields(plainText(l))...)
	}

	return strings.Join(out, " ")
}

func refused(kinds, name, verb, object string) string {
	return fmt.Sprintf("Error from server (Forbidden): %s %q is forbidden: User \"visitor\" cannot %s resource %q",
		kinds, name, verb, object)
}

func TestDeleteIsRefused(t *testing.T) {
	t.Parallel()

	const lead = "lead-software-engineer"

	tcs := map[string]struct {
		keys  []string
		kinds string
		name  string
	}{
		"home":       {nil, "posts", "nix-everything"},
		"post":       {[]string{"1"}, "posts", "nix-everything"},
		"reading":    {[]string{"1", "enter"}, "posts", "nix-everything"},
		"describe":   {[]string{"1", "d"}, "posts", "nix-everything"},
		"project":    {[]string{"2", "/", "kclipper", "enter"}, "projects", "kclipper"},
		"role":       {[]string{"3", "down"}, "roles", lead},
		"whole CV":   {[]string{"3"}, "cvs", "jacob-colvin"},
		"link":       {[]string{"4"}, "links", "email"},
		"sponsor":    {[]string{"5"}, "sponsors", "andrew-brown"},
		"from event": {[]string{":", "ev promoted", "enter"}, "roles", lead},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := start(t, 80, 24)
			press(m, tc.keys...)

			before := crumbs(m)

			press(m, "ctrl+k")
			fits(t, m, "confirmation")
			assert.Equal(t, append(before, "delete"), crumbs(m))
			assert.Equal(t, "Delete "+strings.TrimSuffix(tc.kinds, "s")+"/"+tc.name+"?", dialogText(t, m))

			press(m, "enter")
			fits(t, m, "refusal")
			assert.Equal(t, append(before, "delete"), crumbs(m))
			assert.Equal(t, refused(tc.kinds, tc.name, "delete", tc.kinds), dialogText(t, m))

			press(m, "enter")
			assert.Equal(t, before, crumbs(m), "enter closes the refusal")
		})
	}
}

func TestCancelDelete(t *testing.T) {
	t.Parallel()

	m := start(t, 80, 24)
	press(m, "2", "down")

	// The last row also holds the messages.
	body := func() []string { return screenLines(m)[:m.h-1] }
	before := body()

	press(m, "ctrl+k")
	assert.NotEqual(t, before, body())
	press(m, "esc")
	assert.Equal(t, before, body())

	// A filter remains after the first esc.
	press(m, "/", "kat", "enter", "ctrl+k", "esc")
	assert.Equal(t, "kat", topAs[*table](t, m).filter)

	press(m, "ctrl+k", "enter", "esc")
	assert.Equal(t, []string{"home", "projects"}, crumbs(m), "esc closes the refusal")
}

func TestNothingToDelete(t *testing.T) {
	t.Parallel()

	for name, keys := range map[string][]string{
		"help": {"?"}, "aliases": {"ctrl+a"}, "sections": append(slices.Clone(shortPost), "s"),
		"no match": {"1", "/", "zzzz", "enter"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := start(t, 80, 24)
			press(m, keys...)

			before := crumbs(m)
			press(m, "ctrl+k")
			assert.Equal(t, before, crumbs(m))
		})
	}
}

func TestRefusedCommands(t *testing.T) {
	t.Parallel()

	const post = "nix-everything"

	tcs := map[string]struct {
		keys []string
		want string
	}{
		"delete asks first": {[]string{"1", ":delete", "enter"}, "Delete post/nix-everything?"},
		"delete":            {[]string{"1", ":delete", "enter", "enter"}, refused("posts", post, "delete", "posts")},
		"kill":              {[]string{"1", ":kill", "enter", "enter"}, refused("posts", post, "delete", "posts")},
		"edit":              {[]string{"1", ":edit", "enter"}, refused("posts", post, "patch", "posts")},
		"scale":             {[]string{"1", ":scale", "enter"}, refused("posts", post, "patch", "posts/scale")},
		"a path": {
			[]string{"1", ":edit Project/kclipper", "enter"},
			refused("projects", "kclipper", "patch", "projects"),
		},
		"a kind and a name": {
			[]string{":scale role lead-software-engineer --replicas 2", "enter"},
			refused("roles", "lead-software-engineer", "patch", "roles/scale"),
		},
		"a plural kind and a name": {
			[]string{":edit roles lead-software-engineer", "enter"},
			refused("roles", "lead-software-engineer", "patch", "roles"),
		},
		"a plural path": {
			[]string{":delete Posts/nix-everything", "enter", "enter"},
			refused("posts", post, "delete", "posts"),
		},
		"a name": {[]string{":edit email", "enter"}, refused("links", "email", "patch", "links")},
		"below the aliases": {
			[]string{"1", "ctrl+a", "/", "edit", "enter", "enter"},
			refused("posts", post, "patch", "posts"),
		},
		"after another one": {
			[]string{"1", ":scale", "enter", ":edit", "enter"},
			refused("posts", post, "patch", "posts"),
		},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := start(t, 120, 36)
			press(m, tc.keys...)
			fits(t, m, name)
			assert.Equal(t, tc.want, dialogText(t, m))
			assert.LessOrEqual(t, len(m.stack), 3)
		})
	}

	m := start(t, 80, 24)
	press(m, "1", ":delete nope", "enter")
	assert.Equal(t, `"nope" was not found`, m.flash)
	assert.True(t, m.flashBad)

	press(m, "/", "zzzz", "enter", ":edit", "enter")
	assert.Equal(t, "Select a row to edit first.", m.flash)
	assert.Equal(t, []string{"home", "posts"}, crumbs(m))
}

// A command on a table without rows does not act on the screen below it.
func TestRefusedCommandsNeedARow(t *testing.T) {
	t.Parallel()

	for _, view := range []string{"posts", "projects", "cv", "links", "sponsors", "events", podsView, secretsView} {
		for _, command := range []string{"delete", "edit", "scale"} {
			m := start(t, 80, 24)
			press(m, ":"+view+" zzzz", "enter", ":"+command, "enter")
			assert.Equal(t, []string{"home", view}, crumbs(m), command)
			assert.Equal(t, "Select a row to "+command+" first.", m.flash)

			// The help opens on top of the table, and the command closes it.
			press(m, "?", ":"+command, "enter")
			assert.Equal(t, []string{"home", view}, crumbs(m), command)
		}
	}

	// The site might have no sponsors.
	m := start(t, 80, 24)
	press(m, "5")

	topAs[*table](t, m).rows = nil

	press(m, ":delete", "enter")
	assert.Equal(t, []string{"home", "sponsors"}, crumbs(m))
}

func TestDialogsDoNotPileUp(t *testing.T) {
	t.Parallel()

	m := start(t, 80, 24)
	press(m, "1", "enter")

	for range 3 {
		press(m, "ctrl+k", "ctrl+k", "?", "ctrl+a", "c", "d", "y", ":delete email", "enter", "?")
		assert.Equal(t, []string{"home", "posts", "nix-everything", "delete", "help"}, crumbs(m))
	}

	press(m, "2")
	assert.Equal(t, []string{"home", "projects"}, crumbs(m), "a number key leaves the dialog")
}

func TestRefusalNamesTheVisitor(t *testing.T) {
	t.Parallel()

	for user, want := range map[string]string{
		"jacob": `User "jacob" cannot`, "": `User "visitor" cannot`, "\u200d": `User "visitor" cannot`,
	} {
		m := start(t, 60, 20)
		m.meet(visitor.Facts{User: user})
		press(m, "1", "ctrl+k", "enter")
		assert.Contains(t, dialogText(t, m), want)
	}
}

// The longest names and the smallest windows still show the keys.
func TestDialogFits(t *testing.T) {
	t.Parallel()

	users := []string{"visitor", strings.Repeat("x", 64), strings.Repeat("\u6f22", 64)}

	for _, size := range [][2]int{{60, 20}, {80, 24}, {120, 36}, {300, 90}} {
		for _, user := range users {
			m := start(t, size[0], size[1])
			m.meet(visitor.New(user, "", "", ""))
			press(m, "1", "end", "up")
			require.Greater(t, len(m.top().resource().name), 50)
			press(m, "ctrl+k")
			fits(t, m, "confirmation")
			press(m, "enter")
			fits(t, m, "refusal")

			press(m, ":")
			fits(t, m, "refusal and bar")

			body := strings.Join(screenLines(m)[m.bodyY():m.bodyY()+m.bodyH()], "\n")
			assert.Contains(t, body, "<esc> Close")
			assert.Contains(t, body, `cannot`)
		}
	}
}

func TestOver(t *testing.T) {
	t.Parallel()

	const wide = "\u6f22"

	for below, want := range map[string]string{
		"0123456789":                     "012abcd789",
		wide + wide + wide + wide + wide: wide + " abcd " + wide,
		"\x1b[31m0123456789\x1b[m":       "012abcd789",
	} {
		got := over(below, "abcd", 3)
		assert.Equal(t, want, plainText(got))
		assert.Equal(t, 10, width(got))
	}

	styled := over("\x1b[31m0123456789\x1b[m", "abcd", 3)
	assert.Contains(t, styled, "\x1b[31m012")
	assert.Regexp(t, `abcd\x1b\[31m789`, styled, "the color returns after the box")
}

func TestDialogMouse(t *testing.T) {
	t.Parallel()

	m := start(t, 80, 24)
	press(m, "1", "ctrl+k")

	posts, ok := m.stack[1].(*table)
	require.True(t, ok)

	// The rows and the titles of the table below do not take clicks.
	click(t, m, "NAME")
	assert.Equal(t, []string{"home", "posts", "delete"}, crumbs(m))
	assert.Equal(t, 6, posts.sortCol)

	// The keys of the header come after the dialog in a window of this size.
	click(t, m, "<enter>")
	assert.Equal(t, refused("posts", "nix-everything", "delete", "posts"), dialogText(t, m))
	click(t, m, "<esc>")
	assert.Equal(t, []string{"home", "posts"}, crumbs(m))

	press(m, "ctrl+k")
	click(t, m, "<home>")
	assert.Equal(t, []string{"home"}, crumbs(m))
}

func TestScaleJacob(t *testing.T) {
	t.Parallel()

	site, err := loadSite()
	require.NoError(t, err)

	before, err := json.Marshal(site) //nolint:musttag // The test compares two encodings of one type.
	require.NoError(t, err)

	m := start(t, 80, 24)
	press(m, "3")

	rows := len(topAs[*table](t, m).rows)

	for range 2 {
		press(m, ":scale --replicas=2", "enter")
		fits(t, m, "scale")

		text := dialogText(t, m)
		assert.Contains(t, text, "cv/jacob-colvin scaled")
		assert.Contains(t, text, "jacob-colvin Running")
		assert.Contains(t, text, "jacob-colvin-2 Pending Insufficient coffee")
		press(m, "esc")
	}

	// The open table and each later one show the replica one time.
	for range 2 {
		cv := topAs[*table](t, m)
		require.Len(t, cv.rows, rows+1)
		assert.Zero(t, cv.cursor)
		assert.Equal(t, "cv/jacob-colvin-2", cv.rows[1].res.path())
		assert.Regexp(t, `cv/jacob-colvin-2 +Pending`, strings.Join(screenLines(m), "\n"))
		press(m, "0", "3")
	}

	press(m, "down", "d")
	assert.Regexp(t, `Reason: +Insufficient coffee`, strings.Join(screenLines(m), "\n"))
	press(m, "ctrl+k", "enter")
	assert.Equal(t, refused("cvs", "jacob-colvin-2", "delete", "cvs"), dialogText(t, m))

	after, err := json.Marshal(site) //nolint:musttag // The test compares two encodings of one type.
	require.NoError(t, err)
	assert.JSONEq(t, string(before), string(after))

	other := start(t, 80, 24)
	press(other, "3")
	assert.Len(t, topAs[*table](t, other).rows, rows, "other sessions do not see the replica")
}

// The cursor remains on its row when the replica takes a place above it.
func TestScaleKeepsTheCursor(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	press(m, "3", "down", "down")

	name := m.top().resource().name
	press(m, ":scale jacob-colvin", "enter", "esc")
	assert.Equal(t, name, m.top().resource().name)
}
