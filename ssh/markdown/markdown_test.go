package markdown_test

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/MacroPower/macropower.github.io/ssh/content"
	"github.com/MacroPower/macropower.github.io/ssh/markdown"
)

func plain(d markdown.Doc) []string {
	out := make([]string, len(d.Lines))
	for i, l := range d.Lines {
		out[i] = ansi.Strip(l)
	}

	return out
}

func TestRender(t *testing.T) {
	t.Parallel()

	tcs := map[string]struct {
		src   string
		width int
		wide  func(int) string
		want  []string
	}{
		"a paragraph wraps at spaces and hyphens": {
			src:   "one two three\nfours five-six",
			width: 13,
			want:  []string{"one two three", "fours five-", "six"},
		},
		"a list item keeps its indent": {
			src:   "- one two three four",
			width: 13,
			want:  []string{"• one two", "  three four"},
		},
		"a quote keeps its bar": {
			src:   "> one two\n> three four",
			width: 13,
			want:  []string{"│ one two", "│ three four"},
		},
		"a comment repeats its marker": {
			src:   "```sh\n# one two three four five six seven\n```",
			width: 30,
			want:  []string{"  # one two three four five", "  # six seven"},
		},
		"a bare URL loses its scheme": {
			src:   "https://a.io/b",
			width: 13,
			want:  []string{"a.io/b"},
		},
		"a diagram is cut at the room": {
			src:   "```\n└── one two three four five six\n```",
			width: 13,
			want:  []string{"  └── one two three\u2026"},
		},
		"a note replaces a wide diagram": {
			src:   "one\n```\n└── one two three four five six\n```\ntwo",
			width: 20,
			wide:  func(n int) string { return fmt.Sprintf("It needs %d columns.", n) },
			want:  []string{"one", "", "It needs 33 columns.", "", "two"},
		},
		"a table wraps its cells": {
			src:   "one\n| A | Name |\n|---|:--|\n| 1 | one two three |\n| 2 | [four](https://a.io) |",
			width: 16,
			want:  []string{"one", "", " A │ Name", "───┼────────────", " 1 │ one two", "   │ three", " 2 │ four"},
		},
		"a table without outer pipes": {
			src:   "A | B\n--|--\n1 | 2\n\nthree\nfour",
			width: 16,
			want:  []string{" A      │ B", "────────┼───────", " 1      │ 2", "", "three four"},
		},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(
				t,
				tc.want,
				plain(markdown.Render(tc.src, markdown.Options{Width: tc.width, Room: 20, WideDiagram: tc.wide})),
			)
		})
	}
}

func TestRenderColors(t *testing.T) {
	t.Parallel()

	d := markdown.Render("## Name\n\n### Sub\n\n`code` text", markdown.Options{
		Width: 40, Room: 40, Palette: markdown.Palette{Heading: "#010203", Subheading: "#040506", Code: "#070809"},
	})
	all := strings.Join(d.Lines, "\n")
	assert.Contains(t, all, "38;2;1;2;3")
	assert.Contains(t, all, "38;2;4;5;6")
	assert.Contains(t, all, "38;2;7;8;9")
}

func TestImages(t *testing.T) {
	t.Parallel()

	d := markdown.Render(
		"one\n\n[a](https://a.io/1.png)\n\n[b](https://b.io) two\n\n[c](https://c.io)\n\n## Name",
		markdown.Options{
			Width: 40, Room: 40,
			Image: func(url string) []string {
				if url != "https://a.io/1.png" {
					return nil
				}

				return []string{"##", "##"}
			},
		},
	)
	assert.Equal(t, []string{"one", "", "##", "##", "a", "", "b two", "", "c", "", "Name"}, plain(d))
	assert.Equal(t, []int{2}, d.Images)
	require.Len(t, d.Headings, 1)
	assert.Equal(t, 10, d.Headings[0].Line)
}

func TestHeadings(t *testing.T) {
	t.Parallel()

	src := "intro\n\n## The `one_two` name\n\n```sh\n# not a heading\n```\n\n### A **bold** one\n\ntext"
	want := []markdown.Heading{{Text: "The one_two name", Level: 2}, {Text: "A bold one", Level: 3}}
	assert.Equal(t, want, markdown.Outline(src))

	d := markdown.Render(src, markdown.Options{Width: 60, Room: 60})
	require.Len(t, d.Headings, len(want))

	for i, h := range d.Headings {
		assert.Equal(t, want[i].Text, h.Text)
		assert.Equal(t, want[i].Text, plain(d)[h.Line])
	}
}

// words is the text without the marks of quotes, comments, and wrapping, so
// that two widths compare equal.
func words(d markdown.Doc) string {
	var b strings.Builder

	for _, l := range plain(d) {
		b.WriteString(strings.TrimPrefix(strings.TrimSpace(l), "│ "))
	}

	return strings.NewReplacer(" ", "", "\t", "", "#", "", "//", "").Replace(b.String())
}

func TestPostsKeepTheirText(t *testing.T) {
	t.Parallel()

	site, err := content.Load(os.DirFS("../.."))
	require.NoError(t, err)

	comments := regexp.MustCompile(`(?m)^\s*//.*$`)

	for i := range site.Posts {
		p := &site.Posts[i]

		t.Run(p.Slug, func(t *testing.T) {
			t.Parallel()

			src := comments.ReplaceAllString(p.Body, "")
			whole := markdown.Render(src, markdown.Options{Width: 1000, Room: 1000})

			for _, w := range []int{56, 76} {
				d := markdown.Render(src, markdown.Options{Width: w, Room: 1000})
				assert.Equal(t, words(whole), words(d), "at %d columns", w)
				assert.Len(t, d.Headings, len(markdown.Outline(src)), "at %d columns", w)

				for _, l := range plain(d) {
					if !strings.ContainsAny(l, "│─┌└║╔╚") {
						assert.LessOrEqual(t, ansi.StringWidth(l), w)
					}
				}
			}
		})
	}
}

// The app counts on this to share a page between windows of different widths.
func TestDiagramWidth(t *testing.T) {
	t.Parallel()

	assert.Zero(t, markdown.DiagramWidth("one\n```\ntwo\n```"))
	assert.Equal(t, 9, markdown.DiagramWidth("```\n\t└── a\n```"))

	site, err := content.Load(os.DirFS("../.."))
	require.NoError(t, err)

	for i := range site.Posts {
		p := &site.Posts[i]

		t.Run(p.Slug, func(t *testing.T) {
			t.Parallel()

			render := func(room int) markdown.Doc {
				return markdown.Render(p.Body, markdown.Options{Width: 56, Room: room, WideDiagram: strconv.Itoa})
			}
			enough := max(56, markdown.DiagramWidth(p.Body))
			assert.Equal(t, render(enough), render(enough+20))
		})
	}
}
