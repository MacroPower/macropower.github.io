package clip

import (
	"cmp"
	"slices"
	"sync/atomic"
)

const (
	// PaletteStart is the first color of the palette that every terminal shows
	// the same. Users choose the 16 colors before it.
	paletteStart = 16

	// MixSize is how many pixels a mix covers, which are the sides of
	// [mixOrder] multiplied.
	mixSize = 16
)

// mix holds colors of the palette, from dark to light. Side by side, they look
// like a color that the palette does not have.
type mix [mixSize]uint8

var (
	// Palette is the cube of 6 by 6 by 6 colors and the 24 grays after it.
	palette = func() [][3]int {
		var out [][3]int

		levels := [...]int{0, 95, 135, 175, 215, 255}
		for _, r := range levels {
			for _, g := range levels {
				for _, b := range levels {
					out = append(out, [3]int{r, g, b})
				}
			}
		}

		for i := range 24 {
			gray := 8 + 10*i
			out = append(out, [3]int{gray, gray, gray})
		}

		return out
	}()

	// MixOrder gives each pixel of a square its color of a mix. It spreads the
	// dark and the light ones evenly.
	mixOrder = [4][4]int{{0, 8, 2, 10}, {12, 4, 14, 6}, {3, 11, 1, 9}, {15, 7, 13, 5}}

	// Mixes keeps every mix that a player used, because newMix is slow. The
	// index is a color with 5 bits for each channel.
	mixes [1 << 15]atomic.Pointer[mix]
)

// paletteColor returns the color of the palette for the pixel at column x and
// row y of a clip. The pattern of a mix does not move from frame to frame.
func paletteColor(c color, x, y int) uint8 {
	r, g, b := int(c>>11), int(c>>6&0x1f), int(c&0x1f)
	slot := &mixes[r<<10|g<<5|b]

	m := slot.Load()
	if m == nil {
		m = newMix([3]int{r<<3 | r>>2, g<<3 | g>>2, b<<3 | b>>2})
		slot.Store(m)
	}

	return m[mixOrder[y%4][x%4]]
}

// newMix picks one color after the other. Each pick makes up for a part of the
// error of the picks before it. Making up for all of it gets closer to c, but
// it mixes colors that are so different that the picture looks grainy.
func newMix(c [3]int) *mix {
	var (
		m      mix
		missed [3]int
	)

	for i := range m {
		want := c
		for ch := range want {
			want[ch] = min(max(want[ch]+missed[ch]/2, 0), 255)
		}

		best := nearest(want)
		for ch := range missed {
			missed[ch] += c[ch] - palette[best][ch]
		}

		m[i] = uint8(paletteStart + best) //nolint:gosec // The palette ends at 255.
	}

	slices.SortFunc(m[:], func(a, b uint8) int {
		return cmp.Compare(luma(palette[a-paletteStart]), luma(palette[b-paletteStart]))
	})

	return &m
}

func nearest(c [3]int) int {
	best, least := 0, -1

	for i, p := range palette {
		if d := distance(c, p); least < 0 || d < least {
			best, least = i, d
		}
	}

	return best
}

// distance compares the brightness of two colors in addition to their
// channels, because the eye notices a wrong brightness more than a wrong hue.
func distance(a, b [3]int) int {
	dr, dg, db := a[0]-b[0], a[1]-b[1], a[2]-b[2]
	light := (luma(a) - luma(b)) / 1000

	return (299*dr*dr+587*dg*dg+114*db*db)*3/4/1000 + light*light
}

// luma returns the brightness of c, from 0 to 255,000.
func luma(c [3]int) int { return 299*c[0] + 587*c[1] + 114*c[2] }
