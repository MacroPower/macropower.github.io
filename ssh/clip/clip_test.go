package clip_test

import (
	"bytes"
	"image"
	"image/color"
	"math/rand/v2"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/MacroPower/macropower.github.io/ssh/clip"
)

// noise returns an image in which about one cell of three differs from last.
func noise(r *rand.Rand, last *image.RGBA, cols, rows int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, cols, 2*rows))
	if last != nil {
		copy(img.Pix, last.Pix)
	}

	for y := range 2 * rows {
		for x := range cols {
			if last == nil || r.IntN(6) == 0 {
				img.SetRGBA(x, y, color.RGBA{uint8(r.IntN(256)), uint8(r.IntN(256)), uint8(r.IntN(256)), 255})
			}
		}
	}

	return img
}

func noises(n, cols, rows int) []*image.RGBA {
	r := rand.New(rand.NewPCG(1, 2))
	images := make([]*image.RGBA, n)

	var last *image.RGBA

	for i := range images {
		images[i] = noise(r, last, cols, rows)
		last = images[i]
	}

	return images
}

// screen is a terminal that knows the codes that a player uses.
type screen struct {
	cells map[image.Point][2]color.RGBA
	at    image.Point
	pen   [2]color.RGBA
}

func (s *screen) write(t *testing.T, codes string) {
	t.Helper()

	p := ansi.NewParser()

	for state := byte(0); codes != ""; {
		seq, width, n, next := ansi.DecodeSequence(codes, state, p)
		state, codes = next, codes[n:]

		switch {
		case seq == "▀":
			s.cells[s.at] = s.pen
			s.at.X += width

		case strings.HasSuffix(seq, "H"):
			row, _ := p.Param(0, 1)
			col, _ := p.Param(1, 1)
			s.at = image.Pt(col-1, row-1)

		case strings.HasSuffix(seq, "m") && len(p.Params()) == 5:
			kind, _ := p.Param(0, 0)
			r, _ := p.Param(2, 0)
			g, _ := p.Param(3, 0)
			b, _ := p.Param(4, 0)
			s.pen[(kind-38)/10] = color.RGBA{uint8(r), uint8(g), uint8(b), 255}

		case seq == ansi.ResetStyle, strings.HasPrefix(seq, "\x1b[?2026"):
		default:
			t.Fatalf("unexpected output %q", seq)
		}
	}
}

func (s *screen) shows(t *testing.T, img *image.RGBA, x, y int) {
	t.Helper()

	size := img.Bounds().Size()
	require.Len(t, s.cells, size.X*size.Y/2, "nothing outside of the clip")

	for py := range size.Y {
		for px := range size.X {
			want, got := img.RGBAAt(px, py), s.cells[image.Pt(x+px, y+py/2)][py%2]
			require.InDelta(t, want.R, got.R, 12)
			require.InDelta(t, want.G, got.G, 12)
			require.InDelta(t, want.B, got.B, 12)
		}
	}
}

func newClip(t *testing.T, images []*image.RGBA, cols, rows int) *clip.Clip {
	t.Helper()

	c, err := clip.New(cols, rows, 12, images)
	require.NoError(t, err)

	var file bytes.Buffer

	require.NoError(t, clip.Write(&file, []*clip.Clip{c}))

	clips, err := clip.Read(&file)
	require.NoError(t, err)
	require.Equal(t, []*clip.Clip{c}, clips)

	return clips[0]
}

func TestPlayer(t *testing.T) {
	t.Parallel()

	images := noises(20, 7, 5)
	c := newClip(t, images, 7, 5)

	t.Run("shows every frame", func(t *testing.T) {
		t.Parallel()

		p, s := clip.NewPlayer(c), &screen{cells: map[image.Point][2]color.RGBA{}}
		for n, img := range images {
			p.Seek(n)
			s.write(t, p.Paint(3, 2, false))
			s.shows(t, img, 3, 2)
		}
	})

	t.Run("skips frames", func(t *testing.T) {
		t.Parallel()

		p, s := clip.NewPlayer(c), &screen{cells: map[image.Point][2]color.RGBA{}}
		for _, n := range []int{0, 7, 8, 19} {
			p.Seek(n)
			s.write(t, p.Paint(0, 0, false))
			s.shows(t, images[n], 0, 0)
		}

		p.Seek(100)
		assert.Empty(t, p.Paint(0, 0, false), "nothing changes after the last frame")
	})

	t.Run("draws all cells after a redraw", func(t *testing.T) {
		t.Parallel()

		p := clip.NewPlayer(c)
		p.Seek(9)
		p.Paint(0, 0, false)
		p.Redraw()

		s := &screen{cells: map[image.Point][2]color.RGBA{}}
		s.write(t, p.Paint(1, 1, false))
		s.shows(t, images[9], 1, 1)
	})
}

func TestPaintFewColors(t *testing.T) {
	t.Parallel()

	// The levels of the palette from 16 to 255.
	rgb := func(n int) [3]int {
		if n >= 232 {
			return [3]int{8 + 10*(n-232), 8 + 10*(n-232), 8 + 10*(n-232)}
		}

		levels := [...]int{0, 95, 135, 175, 215, 255}

		return [3]int{levels[(n-16)/36], levels[(n-16)/6%6], levels[(n-16)%6]}
	}

	tcs := map[string]struct {
		c color.RGBA
		// How far the average can be from the color.
		off float64
	}{
		"in the palette": {c: color.RGBA{R: 255, A: 255}, off: 0},
		"black":          {c: color.RGBA{A: 255}, off: 0},
		"skin":           {c: color.RGBA{R: 150, G: 95, B: 100, A: 255}, off: 20},
		"hair":           {c: color.RGBA{R: 90, G: 50, B: 35, A: 255}, off: 20},
		"dark suit":      {c: color.RGBA{R: 30, G: 28, B: 40, A: 255}, off: 20},
		"wall":           {c: color.RGBA{R: 165, G: 155, B: 200, A: 255}, off: 20},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			img := image.NewRGBA(image.Rect(0, 0, 4, 4))
			for i := range 16 {
				img.SetRGBA(i%4, i/4, tc.c)
			}

			p := clip.NewPlayer(newClip(t, []*image.RGBA{img}, 4, 2))
			p.Seek(0)

			codes := p.Paint(0, 0, true)
			assert.NotContains(t, codes, "8;2;")

			var (
				pen [2]int
				sum [3]float64
			)

			for _, m := range regexp.MustCompile(`\x1b\[([34])8;5;(\d+)m|▀`).FindAllStringSubmatch(codes, -1) {
				if m[1] != "" {
					n, err := strconv.Atoi(m[2])
					require.NoError(t, err)

					pen[m[1][0]-'3'] = n

					continue
				}

				for _, n := range pen {
					for ch, v := range rgb(n) {
						sum[ch] += float64(v) / 16
					}
				}
			}

			assert.InDelta(t, tc.c.R, sum[0], tc.off)
			assert.InDelta(t, tc.c.G, sum[1], tc.off)
			assert.InDelta(t, tc.c.B, sum[2], tc.off)
		})
	}
}

func TestSmallChangesDrawNothing(t *testing.T) {
	t.Parallel()

	images := []*image.RGBA{image.NewRGBA(image.Rect(0, 0, 4, 4)), image.NewRGBA(image.Rect(0, 0, 4, 4))}
	images[1].SetRGBA(1, 1, color.RGBA{R: 5, G: 5, B: 5, A: 255})

	p := clip.NewPlayer(newClip(t, images, 4, 2))
	p.Seek(0)
	p.Paint(0, 0, false)
	p.Seek(1)
	assert.Empty(t, p.Paint(0, 0, false))
}

func TestTimes(t *testing.T) {
	t.Parallel()

	c := newClip(t, noises(24, 2, 2), 2, 2)
	assert.Equal(t, 2*time.Second, c.Length())

	for n := 1; n < 24; n++ {
		assert.Equal(t, n, c.FrameAt(c.Start(n)))
		assert.Equal(t, n-1, c.FrameAt(c.Start(n)-1))
	}
}

func TestReadDamagedFile(t *testing.T) {
	t.Parallel()

	c, err := clip.New(7, 5, 10, noises(3, 7, 5))
	require.NoError(t, err)

	var file bytes.Buffer

	require.NoError(t, clip.Write(&file, []*clip.Clip{c}))

	r := rand.New(rand.NewPCG(3, 4))

	for i := range file.Len() {
		_, err := clip.Read(bytes.NewReader(file.Bytes()[:i]))
		require.Error(t, err)

		damaged := bytes.Clone(file.Bytes())
		damaged[i] ^= byte(1 + r.IntN(255))

		// Some damage changes only colors. A clip that loads must play.
		clips, err := clip.Read(bytes.NewReader(damaged))
		if err != nil {
			continue
		}

		for _, c := range clips {
			p := clip.NewPlayer(c)
			p.Seek(c.FrameAt(c.Length()))
			p.Paint(0, 0, false)
		}
	}

	_, err = clip.New(7, 5, 10, noises(1, 7, 4))
	require.Error(t, err, "the images must have the size of the clip")

	_, err = clip.New(7, 5, 10, nil)
	require.Error(t, err)
}
