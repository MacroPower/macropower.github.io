package ui

import (
	"context"
	"image"
	"io"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	tea "charm.land/bubbletea/v2"
)

// kat opens a post with two pictures.
var kat = []string{"1", "/", "kat", "enter", "enter"}

// startSharp opens a post with pictures in a terminal that shows them in full.
func startSharp(t *testing.T) *model {
	t.Helper()

	m := start(t, 120, 36)
	m.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty})
	press(m, kat...)
	require.Len(t, topAs[*reader](t, m).page.pictures, 2)

	return m
}

// toPicture scrolls picture i to the top of the window.
func toPicture(t *testing.T, m *model, i int) {
	t.Helper()

	r := topAs[*reader](t, m)
	for r.top < r.page.pictures[i].line {
		press(m, "down")
	}
}

// ssh/CLAUDE.md says how to add the picture of an image.
func TestEveryImageHasAPicture(t *testing.T) {
	t.Parallel()

	site, err := loadSite()
	require.NoError(t, err)

	all, err := pictures()
	require.NoError(t, err)

	links := regexp.MustCompile(`\[View image[^\]]*\]\(([^)]+)\)`)
	used := map[string]bool{}

	for i := range site.Posts {
		found := links.FindAllStringSubmatch(site.Posts[i].Body, -1)
		p := postReader(newLibrary(), postResource(&site.Posts[i], today), true).build(measure, measure)
		assert.Len(t, p.pictures, len(found),
			"each image of %s needs a picture and a paragraph of its own", site.Posts[i].Slug)

		for _, l := range found {
			name := pictureFile(l[1])
			used[name] = true

			assert.Contains(t, all, name, "add ui/pictures/%s for an image of %s", name, site.Posts[i].Slug)
		}
	}

	for name, img := range all {
		assert.True(t, used[name], "no post shows ui/pictures/%s", name)
		assert.Equal(t, 10*measure, img.Bounds().Dx(), "the width of ui/pictures/%s", name)
		assert.IsType(t, &image.Paletted{}, img, "ui/pictures/%s takes the most memory without a palette", name)
	}
}

func TestHalfBlocks(t *testing.T) {
	t.Parallel()

	p, ok := newPicture("https://jacobcolvin.com/k8up.drawio.svg", 76)
	require.True(t, ok)
	assert.Equal(t, 24, p.rows)

	lines := p.halfBlocks()
	require.Len(t, lines, p.rows)

	for i, l := range lines {
		assert.Equal(t, 76, width(l), "line %d", i)
	}

	white := "\x1b[48;2;255;255;255m"
	assert.True(t, strings.HasPrefix(lines[0], white+"   "), "%q", lines[0])

	_, ok = newPicture("https://example.com/none.png", 76)
	assert.False(t, ok)
}

func TestPicturesInAPost(t *testing.T) {
	t.Parallel()

	tcs := map[string]struct {
		profile colorprofile.Profile
		want    int
	}{
		"24-bit color": {profile: colorprofile.TrueColor, want: 2},
		"16 colors":    {profile: colorprofile.ANSI, want: 2},
		"no color":     {profile: colorprofile.ASCII},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := start(t, 120, 36)
			m.Update(tea.ColorProfileMsg{Profile: tc.profile})
			press(m, kat...)

			r := topAs[*reader](t, m)
			require.Len(t, r.page.pictures, tc.want)
			assert.Equal(t, tc.want > 0, strings.Contains(strings.Join(r.page.lines, ""), "▀"))

			// The link remains below the picture.
			for _, p := range r.page.pictures {
				assert.Contains(t, r.page.lines[p.line], "\x1b[48;2;")
				assert.Contains(t, plainText(r.page.lines[p.line+p.rows]), "View image: ")
			}
		})
	}
}

// Output of a command can go to a file or a small terminal.
func TestCommandsPrintNoPictures(t *testing.T) {
	t.Parallel()

	site, err := loadSite()
	require.NoError(t, err)

	out, ok := New(site).Run("posts introducing-kat", 120, colorprofile.TrueColor)
	require.True(t, ok)
	assert.NotContains(t, string(out), "▀")
	assert.Contains(t, ansi.Strip(string(out)), "View image: demo")
}

func TestSharpPictures(t *testing.T) {
	t.Parallel()

	m := startSharp(t)
	toPicture(t, m, 0)

	r := topAs[*reader](t, m)
	p := r.page.pictures[0]
	first := m.View().Images[0]

	// The picture covers its half blocks, which do not show.
	assert.Equal(t, r.inset, first.X)
	assert.Equal(t, m.bodyY()+2, first.Y)
	assert.Equal(t, [2]int{76, p.rows}, [2]int{first.Width, first.Height})
	assert.Equal(t, image.Rect(first.X, first.Y, first.X+76, first.Y+r.rows), *first.Clip)
	assert.NotContains(t, m.View().Content, "▀")

	press(m, "down")
	assert.Equal(t, first.Y-1, m.View().Images[0].Y)

	// It remains in the list while it does not show, so that the terminal does
	// not get it again.
	for _, k := range []string{"?", "s", "d", "ctrl+k", "end"} {
		press(m, k)

		images := m.View().Images
		require.NotEmpty(t, images, k)
		assert.Same(t, first.Image, images[0].Image, k)

		if k != "end" {
			assert.True(t, images[0].Clip.Empty(), k)
			press(m, "esc")
			assert.False(t, m.View().Images[0].Clip.Empty(), k)
		}
	}

	resize(m, 50, 10)
	assert.True(t, m.View().Images[0].Clip.Empty(), "in a small window")

	resize(m, 120, 36)
	press(m, "esc")
	assert.Empty(t, m.View().Images, "after the post closes")
}

func TestPictureBehindADialog(t *testing.T) {
	t.Parallel()

	m := startSharp(t)
	toPicture(t, m, 0)
	assert.NotContains(t, m.View().Content, "▀")

	press(m, "ctrl+k")
	assert.IsType(t, &dialog{}, m.top())
	assert.Contains(t, m.View().Content, "▀", "half blocks cannot cover the dialog")
}

func TestGallery(t *testing.T) {
	t.Parallel()

	shared := newGallery()
	sharp := func() *model {
		m := startSharp(t)
		m.gallery.release(m.held)

		m.held, m.gallery = 0, shared
		topAs[*reader](t, m).sharp = nil
		toPicture(t, m, 1)

		return m
	}

	sessions := make([]*model, mostSharp/2)
	for i := range sessions {
		sessions[i] = sharp()
		assert.Len(t, sessions[i].View().Images, 2)
	}

	assert.EqualValues(t, mostSharp, shared.held.Load())

	late := sharp()
	assert.Empty(t, late.View().Images)
	assert.Contains(t, late.View().Content, "▀", "half blocks remain")

	// A closed post and a session that ends make room.
	press(sessions[0], "esc", "esc")
	assert.EqualValues(t, mostSharp-2, shared.held.Load())
	press(late, "up")
	assert.NotEmpty(t, late.View().Images)

	for _, m := range slices.Concat(sessions, []*model{late}) {
		require.NoError(t, m.Close())
		require.NoError(t, m.Close())
	}

	assert.Zero(t, shared.held.Load())

	// The limit of traffic applies also when nobody holds a picture.
	for shared.turns.Allow() {
	}

	assert.False(t, shared.take())
	assert.Zero(t, shared.held.Load())
}

// drain takes every turn of the limiter, so that no other picture gets sharp.
func drain(m *model) {
	for m.gallery.turns.Allow() {
	}
}

// Each upload needs a turn, so what a client can repeat must not lead to an
// upload without one.
func TestEachUploadTakesATurn(t *testing.T) {
	t.Parallel()

	half := tea.ImageSupportMsg{Protocol: tea.ImageProtocolHalfBlocks}

	tcs := map[string]func(m *model){
		"another width":    func(m *model) { resize(m, 70, 36) },
		"width and back":   func(m *model) { resize(m, 70, 36); resize(m, 120, 36) },
		"another protocol": func(m *model) { m.Update(half) },
		"protocol and back": func(m *model) {
			m.Update(half)
			m.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty})
		},
		"protocol and back below a dialog": func(m *model) {
			press(m, "ctrl+k")
			m.Update(half)
			m.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty})
			press(m, "esc")
		},
	}
	for name, change := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := startSharp(t)
			toPicture(t, m, 0)
			require.Len(t, m.View().Images, 1)
			assert.EqualValues(t, 1, m.gallery.held.Load())

			drain(m)
			change(m)
			assert.Empty(t, m.View().Images)
			assert.Zero(t, m.gallery.held.Load())

			toPicture(t, m, 0)
			assert.Contains(t, m.View().Content, "▀", "half blocks replace the picture")
			assert.Empty(t, m.View().Images)
		})
	}
}

func TestOnlyVisiblePicturesTakePlaces(t *testing.T) {
	t.Parallel()

	m := startSharp(t)
	r := topAs[*reader](t, m)
	p := r.page.pictures[0]
	require.Greater(t, p.line, r.rows, "the post opens above its first picture")
	require.GreaterOrEqual(t, r.page.pictures[1].line, p.line+p.rows+r.rows)

	held := func() int { return int(m.gallery.held.Load()) }

	assert.Empty(t, m.View().Images)
	assert.Zero(t, held())

	for r.top+r.rows < p.line {
		press(m, "down")
	}

	assert.Zero(t, held(), "the picture is below the last line")
	press(m, "down")
	assert.Equal(t, 1, held(), "its first line shows")

	r.sharp = nil
	r.top = p.line + p.rows

	m.Update(nil)
	assert.Zero(t, held(), "the picture is above the first line")
	press(m, "up")
	assert.Equal(t, 1, held(), "its last line shows")
	assert.Len(t, m.View().Images, 1)
}

func TestPicturesWait(t *testing.T) {
	t.Parallel()

	tcs := map[string]struct{ hide, show func(m *model) }{
		"while a clip plays": {
			hide: func(m *model) { press(m, ":", encoreName, "enter") },
			show: func(m *model) { press(m, "q") },
		},
		"in a small window": {
			hide: func(m *model) { resize(m, 120, minHeight-1) },
			show: func(m *model) { resize(m, 120, 36) },
		},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := startSharp(t)
			toPicture(t, m, 0)
			require.False(t, m.View().Images[0].Clip.Empty())

			tc.hide(m)
			require.Len(t, m.View().Images, 1)
			assert.True(t, m.View().Images[0].Clip.Empty())

			// The terminal can report its graphics late.
			m.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolHalfBlocks})
			m.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty})
			assert.Empty(t, m.View().Images)
			assert.Zero(t, m.gallery.held.Load())

			tc.show(m)
			require.Len(t, m.View().Images, 1)
			assert.False(t, m.View().Images[0].Clip.Empty())
		})
	}
}

// Some terminals print the question about Kitty graphics as text, so only the
// terminals that understand it get one.
func TestGraphicsCodes(t *testing.T) {
	t.Parallel()

	const graphics = "\x1b_G"

	tcs := map[string]struct {
		reply string // to the question for the name
		env   string
		want  bool
	}{
		"kitty":                {reply: "kitty(0.51.1)", want: true},
		"Ghostty":              {reply: "ghostty 1.2.0", want: true},
		"old kitty":            {reply: "kitty(0.27.1)"},
		"tmux":                 {reply: "tmux 3.6b"},
		"kitty and tmux":       {reply: "kitty(0.51.1)", env: "TMUX=/tmp/tmux-1000/default,1,0"},
		"kitty and GNU screen": {reply: "kitty(0.51.1)", env: "STY=1.pts-0.host"},
		"WezTerm":              {reply: "WezTerm 20250210-000000-abc"},
		"no name":              {},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := start(t, 120, 36)
			press(m, kat...)
			toPicture(t, m, 0)

			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()

			in, keys := io.Pipe()
			t.Cleanup(func() { assert.NoError(t, in.Close()) })

			answers := map[string]string{"a=q": "\x1b_Gi=7577;OK\x1b\\\x1b[?62;c", "a=T": "q"}
			if tc.reply != "" {
				answers[ansi.RequestNameVersion] = "\x1bP>|" + tc.reply + "\x1b\\"
			}

			if !tc.want {
				time.AfterFunc(300*time.Millisecond, func() {
					//nolint:errcheck // The test fails without the key.
					_, _ = io.WriteString(keys, "q")
				})
			}

			term := &terminal{in: keys, answers: answers}
			_, err := tea.NewProgram(m, tea.WithContext(ctx), tea.WithInput(in), tea.WithOutput(term),
				tea.WithWindowSize(120, 36), tea.WithColorProfile(colorprofile.TrueColor),
				tea.WithEnvironment([]string{"TERM=xterm-256color", tc.env}), tea.WithoutSignalHandler()).Run()
			require.NoError(t, err)

			assert.Equal(t, tc.want, strings.Contains(term.out.String(), graphics))
			assert.Equal(t, tc.want, strings.Contains(term.out.String(), ansi.WindowOp(16)), "the check for pictures")
			assert.NotContains(t, term.out.String(), "\x1bP0;1q", "Sixel")
			assert.Equal(t, 1, m.PostsRead())
		})
	}
}
