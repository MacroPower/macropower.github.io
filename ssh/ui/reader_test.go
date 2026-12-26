package ui

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/MacroPower/macropower.github.io/ssh/content"
)

func TestResizeKeepsPlace(t *testing.T) {
	t.Parallel()

	m := start(t, 160, 50)
	press(m, "1", "enter", "tab", "tab", "tab", "tab", "tab")

	r := topAs[*reader](t, m)
	want := r.page.heads[r.section()].Text

	for _, w := range []int{60, 72, 100, 160} {
		resize(m, w, 24)
		assert.Equal(t, want, r.page.heads[r.section()].Text, "at %d columns", w)
	}

	// A text below the current screen keeps its place too.
	press(m, "?")
	resize(m, 60, 20)
	press(m, "esc")
	assert.Equal(t, want, r.page.heads[r.section()].Text)
}

func TestSectionsInAShortPage(t *testing.T) {
	t.Parallel()

	m := start(t, 200, 60)
	press(m, "1", "/", "backups", "enter", "enter")

	r := topAs[*reader](t, m)
	require.NotEmpty(t, r.page.heads)

	for i := range r.page.heads {
		press(m, "tab")
		assert.Equal(t, i, r.section())
	}

	for i := len(r.page.heads) - 2; i >= 0; i-- {
		press(m, "shift+tab")
		assert.LessOrEqual(t, r.section(), i+1)
	}
}

func TestSectionsList(t *testing.T) {
	t.Parallel()

	m := start(t, 80, 24)
	press(m, "1", "enter", "s", "/", "upgrades", "enter", "enter")

	r, ok := m.top().(*reader)
	require.True(t, ok)
	assert.Equal(t, "Upgrades", r.page.heads[r.section()].Text)
	assert.Equal(t, []string{"home", "posts", "nix-everything"}, crumbs(m))
}

func TestSearch(t *testing.T) {
	t.Parallel()

	m := start(t, 100, 30)
	press(m, "1", "enter", "tab", "tab")

	r := topAs[*reader](t, m)
	at := r.top

	press(m, "/", "Docker")
	require.NotEmpty(t, r.found)
	assert.NotEqual(t, at, r.top)

	line := r.found[r.at]
	assert.True(t, line >= r.top && line < r.top+r.rows, "the match shows")
	assert.Contains(t, m.View().Content, sMatch.Render("Docker"))

	press(m, "zz")
	assert.Equal(t, at, r.top, "without a match the text returns to where the search began")
	assert.Contains(t, strings.Join(screenLines(m), "\n"), "no match")

	press(m, "backspace", "backspace", "esc")
	assert.Equal(t, at, r.top)
	assert.Empty(t, r.filter)

	press(m, "/", "docker", "enter", "n", "n")
	assert.Equal(t, 2, r.at)
	press(m, "shift+n")
	assert.Equal(t, 1, r.at)

	at = r.top

	press(m, "esc")
	assert.Empty(t, r.filter)
	assert.Equal(t, at, r.top, "esc ends the search in place")
	assert.Equal(t, []string{"home", "posts", "nix-everything"}, crumbs(m))
}

func TestSearchFindsWrappedText(t *testing.T) {
	t.Parallel()

	tcs := map[string]struct {
		lines []string
		q     string
		want  []int
		marks map[int][][2]int // columns, start and end
	}{
		"in a paragraph": {
			[]string{"", "one two", "three"},
			"two three",
			[]int{1},
			map[int][][2]int{1: {{4, 7}}, 2: {{0, 5}}},
		},
		"in a list item": {
			[]string{"• one", "  two"},
			"one two",
			[]int{0},
			map[int][][2]int{0: {{2, 5}}, 1: {{2, 5}}},
		},
		"in a quote": {
			[]string{"│ one", "│ two"},
			"one two",
			[]int{0},
			map[int][][2]int{0: {{2, 5}}, 1: {{2, 5}}},
		},
		"in a hyphenated": {
			[]string{"one-", "two -", "three"},
			"one-two - three",
			[]int{0},
			map[int][][2]int{0: {{0, 4}}, 1: {{0, 5}}, 2: {{0, 5}}},
		},
		"three lines": {
			[]string{"a b", "c", "d e"},
			"b c d",
			[]int{0},
			map[int][][2]int{0: {{2, 3}}, 1: {{0, 1}}, 2: {{0, 1}}},
		},
		"twice in a line":  {[]string{"Aa b aA"}, "aa", []int{0}, map[int][][2]int{0: {{0, 2}, {5, 7}}}},
		"wide characters":  {[]string{"日本 kat"}, "KAT", []int{0}, map[int][][2]int{0: {{5, 8}}}},
		"not in the next":  {[]string{"one", "", "two"}, "one two", nil, map[int][][2]int{}},
		"nothing to find":  {[]string{"one"}, " ", nil, nil},
		"an empty article": {nil, "one", nil, map[int][][2]int{}},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			found, marks := newIndex(tc.lines).find(tc.q)
			assert.Equal(t, tc.want, found)
			assert.Len(t, marks, len(tc.marks))

			for line, want := range tc.marks {
				var got [][2]int

				for _, r := range marks[line] {
					got = append(got, [2]int{r.Start, r.End})
				}

				assert.Equal(t, want, got, "line %d", line)
			}
		})
	}
}

func TestNextMatchStartsAtTheScreen(t *testing.T) {
	t.Parallel()

	m := start(t, 100, 30)
	press(m, "1", "enter", "/", "nix", "enter")

	r := topAs[*reader](t, m)
	middle := len(r.page.lines) / 2
	r.top = middle

	press(m, "n")
	assert.GreaterOrEqual(t, r.found[r.at], middle)
	assert.Less(t, r.found[r.at-1], middle)

	r.top = middle
	r.at = 0

	press(m, "shift+n")
	assert.Less(t, r.found[r.at], middle)
	assert.GreaterOrEqual(t, r.found[r.at+1], middle)

	press(m, "end")

	r.at = 0
	r.found = r.found[:3]

	press(m, "n")
	assert.Zero(t, r.at, "the search starts again after the last match")
}

func TestSectionAfterABlankLine(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	press(m, "1", "enter")

	r := topAs[*reader](t, m)
	r.top = r.page.heads[2].Line - 1
	assert.Empty(t, plainText(r.page.lines[r.top]))
	assert.Equal(t, 2, r.section())
	press(m, "tab")
	assert.Equal(t, 3, r.section())
}

func TestRolesDifferInTheListOfSections(t *testing.T) {
	t.Parallel()

	for _, w := range []int{112, 120, 160} {
		m := start(t, w, 36)
		press(m, "3", "enter")

		seen := map[string]bool{}

		for _, l := range topAs[*reader](t, m).aside(m, 0)[1:] {
			l = plainText(l)
			assert.False(t, seen[l], "%s shows twice at %d columns", l, w)

			seen[l] = true
		}
	}
}

func TestWideDiagrams(t *testing.T) {
	t.Parallel()

	site, err := loadSite()
	require.NoError(t, err)

	const note = "This diagram needs a window that is 98 columns wide."

	i := slices.IndexFunc(site.Posts, func(p content.Post) bool { return strings.HasPrefix(p.Slug, "linkerd") })
	require.GreaterOrEqual(t, i, 0)

	for w, wide := range map[int]bool{60: false, 80: false, 97: false, 98: true, 120: true} {
		r := postReader(newLibrary(), postResource(&site.Posts[i], today), false)
		r.layout(w, 30, 0)

		text := plainText(strings.Join(r.page.lines, "\n"))
		joined := strings.Join(strings.Fields(text), " ")
		assert.Equal(t, wide, strings.Contains(text, "║   Service   ║"), "at %d", w)
		assert.Equal(t, !wide, strings.Contains(joined, note), "at %d", w)
		assert.NotRegexp(t, `(?m)`+ellipsis+`$`, text, "at %d", w)
	}

	assert.Zero(t, windowFor(widest+1))
}

func TestProgress(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	press(m, "1", "enter")

	r := topAs[*reader](t, m)
	edge := func() string { return screenLines(m)[r.h] }

	assert.Contains(t, edge(), " 16 min left   ")

	last := -1.0
	for r.top < r.limit() {
		assert.Greater(t, r.seen(), last)
		assert.True(t, strings.HasPrefix(edge(), "└"+strings.Repeat("━", min(90, int(r.seen()*118)))))

		last = r.seen()

		press(m, "space")
	}

	assert.Contains(t, edge(), " 100% ")
	assert.NotContains(t, edge(), "left")
	assert.True(t, strings.HasSuffix(edge(), "━━┘"))
}

func TestReadingWidth(t *testing.T) {
	t.Parallel()

	for _, w := range []int{60, 80, 82, 120, 300} {
		m := start(t, w, 36)
		press(m, "3", "enter")

		for _, l := range topAs[*reader](t, m).page.lines {
			assert.LessOrEqual(t, width(l), min(78, w-4))
		}
	}
}
