package ui

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	tea "charm.land/bubbletea/v2"
)

func names(t *table) []string {
	var out []string

	for _, r := range t.visible() {
		out = append(out, r.cells[0].text)
	}

	return out
}

func TestSort(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	press(m, "1", "down")

	posts := topAs[*table](t, m)
	byAge := names(posts)
	assert.Equal(t, "nix-everything", byAge[0])

	press(m, "shift+n")
	assert.IsIncreasing(t, names(posts))
	assert.Equal(t, "introducing-kat", m.top().resource().name, "the cursor follows its row")
	assert.Contains(t, screenLines(m)[8], "NAME↑")

	press(m, "N")
	assert.IsDecreasing(t, names(posts))
	assert.Contains(t, screenLines(m)[8], "NAME↓")

	press(m, "shift+a")
	assert.Equal(t, byAge, names(posts))

	press(m, "W")
	assert.Equal(t, "nix-everything", names(posts)[0], "numbers start with the largest")

	press(m, "3", "A")
	assert.Equal(t, "role/lead-software-engineer", names(topAs[*table](t, m))[0])
	press(m, "A")
	assert.True(t, strings.HasPrefix(names(topAs[*table](t, m))[12], "project/"), "rows without a date come last")
}

func TestSortByEveryHeader(t *testing.T) {
	t.Parallel()

	for _, w := range []int{60, 80, 120, 160, 200} {
		for i, view := range views[1:] {
			m := start(t, w, 36)
			press(m, strconv.Itoa(i+1))

			tb := topAs[*table](t, m)
			for col, p := range tb.places(w - 6) {
				if p.w == 0 {
					continue
				}

				m.View()

				desc := tb.sortCol == col && !tb.desc

				m.Update(tea.MouseClickMsg{X: 2 + p.x, Y: m.bodyY() + 1, Button: tea.MouseLeft})
				assert.Equal(t, tb.cols[col].title, tb.cols[tb.sortCol].title, "%s at %d", view, w)

				if desc {
					assert.True(t, tb.desc)
				}
			}
		}
	}
}

func TestSortKeyVisitsEachColumn(t *testing.T) {
	t.Parallel()

	m := start(t, 160, 36)
	press(m, "3")

	cv := topAs[*table](t, m)

	order := func(key string, n int) []string {
		var out []string

		for range n {
			press(m, key)

			out = append(out, cv.cols[cv.sortCol].title+arrow(cv.desc))
		}

		return out
	}

	assert.Equal(t, []string{"STATUS↑", "STATUS↓", "STARTED↑", "STARTED↓", "STATUS↑"}, order("S", 5))
	assert.Equal(t, []string{"DETAIL↑", "DETAIL↓", "DURATION↓", "DURATION↑", "DETAIL↑"}, order("D", 5))

	// A hidden column does not sort.
	resize(m, 80, 36)
	press(m, "N")
	assert.Equal(t, []string{"DURATION↓", "DURATION↑", "DURATION↓"}, order("D", 3))
}

func TestClearedFilterKeepsTheRow(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	press(m, "2", "/", "kube", "enter", "down")

	name := m.top().resource().name
	press(m, "esc")
	assert.Equal(t, name, m.top().resource().name)
	assert.Len(t, topAs[*table](t, m).visible(), 18)
	assert.Contains(t, strings.Join(screenLines(m), "\n"), "preview("+name+")")
}

func TestPreviewLeavesRoomForRows(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	press(m, "2")

	text := strings.Join(screenLines(m), "\n")
	for _, name := range names(topAs[*table](t, m)) {
		assert.Contains(t, text, "│ "+name+" ")
	}

	assert.Contains(t, text, "https://github.com/MacroPower/MacroPower", "the preview shows")
}

func TestTableColumns(t *testing.T) {
	t.Parallel()

	tcs := map[string]struct {
		w    int
		want string
	}{
		"60":  {60, "NAME READ AGE↑"},
		"80":  {80, "NAME WORDS READ AGE↑"},
		"100": {100, "NAME SERIES WORDS READ AGE↑"},
		"120": {120, "NAME SERIES WORDS READ AGE↑"},
		"160": {160, "NAME SERIES CATEGORIES WORDS READ AGE↑"},
		"200": {200, "NAME TITLE SERIES CATEGORIES WORDS READ AGE↑"},
		"300": {300, "NAME TITLE SERIES CATEGORIES WORDS READ AGE↑"},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			posts := postsTable(start(t, 80, 24).site, today)
			head := posts.header(posts.places(tc.w - 6))
			assert.Equal(t, tc.want, strings.Join(strings.Fields(head.plain.String()), " "))
			assert.LessOrEqual(t, head.x, 220, "a wide window does not stretch the rows")
		})
	}
}

func TestTableShowsItsCursor(t *testing.T) {
	t.Parallel()

	m := start(t, 60, 20)
	press(m, "2")

	projects := topAs[*table](t, m)
	for _, k := range []string{"down", "space", "end", "up", "b", "g", "G"} {
		press(m, k)

		r, _ := projects.selected()
		assert.Contains(
			t,
			m.View().Content,
			sCursor.Render(pad(plainText(projects.line(r, projects.places(54)).plain.String()), 58)),
		)
	}
}

func TestPreview(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	press(m, "1", "/", "linkerd", "enter")

	text := strings.Join(screenLines(m), "\n")
	assert.Contains(t, text, "preview(linkerd-multicluster-without-a-public-ip-addr)")
	assert.Contains(t, text, "SECTIONS")
	assert.Regexp(t, `│ +The Basics +│`, text)

	r := m.top().resource()
	for h := 2; h < 30; h++ {
		ls := preview(r, 76, h)
		assert.LessOrEqual(t, len(ls), h)
		assert.Contains(
			t,
			plainText(strings.Join(ls, "\n")),
			"https://jacobcolvin.com/posts/",
			"the URL shows in %d lines",
			h,
		)
	}
}

func TestSortNameHint(t *testing.T) {
	t.Parallel()

	for name, want := range map[string]bool{
		"posts": true, "projects": true, "cv": true, "links": true, "sponsors": true, "aliases": true,
		"pods": true, "events": false,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := start(t, 120, 36)
			press(m, ":", name, "enter")

			var shown []string

			for _, h := range topAs[*table](t, m).hints() {
				shown = append(shown, h.show)
			}

			assert.Equal(t, want, slices.Contains(shown, "shift-n"), "hints: %v", shown)
		})
	}
}

func TestHintsWork(t *testing.T) {
	t.Parallel()

	sizes := [][2]int{{60, 20}, {120, 60}}

	for name, keys := range map[string][]string{
		"posts": {"1"}, "projects": {"2"}, "cv": {"3"}, "links": {"4"}, "sponsors": {"5"}, "aliases": {"ctrl+a"},
		"events": {":", "ev", "enter"},
		"pods":   {":pods", "enter"}, "logs": {":pods", "enter", "enter"},
		"pod": {":pods", "enter", "d"}, "pod yaml": {":pods", "enter", "y"},
		"secrets": {":secrets", "enter"}, "secret": {":secrets", "enter", "d"}, "secret yaml": {":secrets", "enter", "y"},
		"shell": etcdShell, "used shell": append(slices.Clone(etcdShell), "ls", "enter", "c"),
		"reading": shortPost, "searched": append(slices.Clone(shortPost), "/", "itx", "enter"), "describe": {"3", "d"},
		"yaml": {"3", "y"}, "help": {"?"}, "sections": append(slices.Clone(shortPost), "s"), "home": nil,
		"no rows": {"1", "/", "zzz", "enter"}, "no aliases": {"ctrl+a", "/", "zzz", "enter"},
		"short post": {"1", "end", "up", "enter"}, "one match": {"4", "d", "/", "github.com", "enter"},
		"no match": {"4", "y", "/", "zzz", "enter"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			for _, s := range sizes {
				m := start(t, s[0], s[1])
				press(m, keys...)

				for _, h := range m.hints() {
					m := start(t, s[0], s[1])
					press(m, keys...)

					m.flash = ""
					before := m.View().Content
					cmd := m.press(h)()
					m.layout()
					assert.True(t, cmd != nil || before != m.View().Content, "%s does something at %v", h.show, s)
				}
			}
		})
	}
}
