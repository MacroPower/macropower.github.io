package ui

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/time/rate"

	tea "charm.land/bubbletea/v2"

	"github.com/MacroPower/macropower.github.io/ssh/content"
)

const (
	// PictureEvery and pictureBurst limit how often all visitors together can
	// get a sharp picture, because each one takes up to 150 KB of traffic.
	pictureEvery = 10 * time.Second
	pictureBurst = 60

	// MostSharp is how many sharp pictures all sessions together can hold.
	// Bubble Tea keeps up to 1.6 MB of pixels for each one.
	mostSharp = 6
)

var (
	//go:embed pictures/*.png
	pictureFiles embed.FS

	// Pictures are the decoded images of the posts, by the name of their file.
	// Sessions share them, and Bubble Tea recognizes a picture by its pointer.
	pictures = sync.OnceValues(func() (map[string]image.Image, error) {
		files, err := pictureFiles.ReadDir("pictures")
		if err != nil {
			return nil, fmt.Errorf("list pictures: %w", err)
		}

		out := map[string]image.Image{}

		for _, f := range files {
			b, err := pictureFiles.ReadFile("pictures/" + f.Name())
			if err != nil {
				return nil, fmt.Errorf("read picture: %w", err)
			}

			out[f.Name()], err = png.Decode(bytes.NewReader(b))
			if err != nil {
				return nil, fmt.Errorf("%s: %w", f.Name(), err)
			}
		}

		return out, nil
	})

	// SharpTerminals holds the first version of each terminal that shows
	// pictures through placeholder characters of the Kitty graphics protocol.
	// The names are those of the replies to XTVERSION.
	//
	// Other terminals get half blocks, for two reasons. Bubble Tea asks a
	// terminal about its graphics with a Kitty sequence, and some terminals,
	// such as Terminal.app and urxvt, print it as text. The Sixel and iTerm2
	// protocols also need the whole picture again after each scrolled line.
	sharpTerminals = map[string][]int{
		"ghostty": {1},
		"kitty":   {0, 28},
	}
)

// gallery limits the sharp pictures of all sessions. Without a place in it, a
// picture shows as half blocks. It is safe for concurrent use.
type gallery struct {
	turns *rate.Limiter
	held  atomic.Int32
}

func newGallery() *gallery {
	return &gallery{turns: rate.NewLimiter(rate.Every(pictureEvery), pictureBurst)}
}

// take reports whether one more picture gets a place. The caller must release
// the place.
func (g *gallery) take() bool {
	if g.held.Add(1) <= mostSharp && g.turns.Allow() {
		return true
	}

	g.held.Add(-1)

	return false
}

func (g *gallery) release(n int) { g.held.Add(-int32(n)) } //nolint:gosec // At most mostSharp.

// pictureFile is the name of the file that holds the image at url.
func pictureFile(url string) string {
	return strings.ReplaceAll(content.DisplayURL(url), "/", "-") + ".png"
}

// picture is an image in a [page].
type picture struct {
	image      image.Image
	line       int // the first line that it covers
	cols, rows int
}

// newPicture returns the picture of the image at url with a width of cols
// columns, or false when the app has none.
func newPicture(url string, cols int) (picture, bool) {
	all, err := pictures()
	if err != nil {
		return picture{}, false
	}

	img, ok := all[pictureFile(url)]
	if !ok {
		return picture{}, false
	}

	// A cell is twice as high as it is wide.
	size := img.Bounds().Size()

	return picture{image: img, cols: cols, rows: (size.Y*cols + 2*size.X - 1) / (2 * size.X)}, true
}

// covers reports whether the picture is on line l.
func (p picture) covers(l int) bool { return l >= p.line && l < p.line+p.rows }

// halfBlocks draws the picture with two pixels in each character.
func (p picture) halfBlocks() []string {
	size := p.image.Bounds().Size()
	high := size.Y * p.cols / size.X
	out := make([]string, p.rows)

	for y := range out {
		var (
			b         strings.Builder
			ink, fill color.RGBA // the zero value is no color
		)

		for x := range p.cols {
			top, bottom := p.pixel(x, 2*y, high), p.pixel(x, 2*y+1, high)

			// A blank needs only one color.
			if top != bottom && top != ink {
				fmt.Fprintf(&b, "\x1b[38;2;%d;%d;%dm", top.R, top.G, top.B)

				ink = top
			}

			switch {
			case bottom == fill:
			case bottom.A == 0:
				b.WriteString("\x1b[49m")
			default:
				fmt.Fprintf(&b, "\x1b[48;2;%d;%d;%dm", bottom.R, bottom.G, bottom.B)
			}

			fill = bottom

			if top == bottom {
				b.WriteByte(' ')
			} else {
				b.WriteString("▀")
			}
		}

		out[y] = b.String() + "\x1b[m"
	}

	return out
}

// pixel returns the average color of the part of the image that shows as the
// pixel at x and y, of p.cols by high pixels. Rows past the image have no color.
func (p picture) pixel(x, y, high int) color.RGBA {
	if y >= high {
		return color.RGBA{}
	}

	var r, g, b, n uint32

	at := p.image.Bounds()
	for py := at.Dy() * y / high; py < at.Dy()*(y+1)/high; py++ {
		for px := at.Dx() * x / p.cols; px < at.Dx()*(x+1)/p.cols; px++ {
			pr, pg, pb, _ := p.image.At(at.Min.X+px, at.Min.Y+py).RGBA()
			r, g, b, n = r+pr>>8, g+pg>>8, b+pb>>8, n+1
		}
	}

	// Fewer different colors need fewer escape codes, and nobody sees it.
	few := func(sum uint32) uint8 { return uint8(min((sum/max(n, 1)+4)&^7, 255)) }

	return color.RGBA{R: few(r), G: few(g), B: few(b), A: 255}
}

// sharpen shows the pictures on the screen in full when the [gallery] has a
// place for them. A picture keeps its place until its text closes or its size
// changes, because the terminal keeps the picture too.
func (m *model) sharpen() {
	held := 0

	for _, s := range m.stack {
		if r, ok := s.(*reader); ok {
			held += len(r.sharp)
		}
	}

	m.gallery.release(m.held - held)

	m.held = held

	r, ok := m.top().(*reader)
	if !ok || !m.sharp || m.small() || m.encore != nil {
		return
	}

	for i, p := range r.page.pictures {
		if !r.sharp[i] && p.line < r.top+r.rows && p.line+p.rows > r.top && m.gallery.take() {
			if r.sharp == nil {
				r.sharp = map[int]bool{}
			}

			r.sharp[i] = true
			m.held++
		}
	}
}

// blur removes the sharp pictures of the session. Bubble Tea then forgets them
// and would send them again, so each one needs a new place first.
func (m *model) blur() {
	for _, s := range m.stack {
		if r, ok := s.(*reader); ok {
			r.sharp = nil
		}
	}
}

// Close implements [io.Closer]. It gives the pictures of the session back to
// the [gallery], so call it when the session ends.
func (m *model) Close() error {
	m.gallery.release(m.held)

	m.held = 0

	return nil
}

// images returns the sharp pictures of the open texts. Bubble Tea
// sends a picture again after a view without it, so the list also holds the
// ones that do not show now. They have an empty clip.
func (m *model) images() []tea.Image {
	var out []tea.Image

	for _, s := range m.stack {
		r, ok := s.(*reader)
		if !ok {
			continue
		}

		var clip image.Rectangle

		x, y := r.inset, m.bodyY()+r.lead()
		if m.top() == s && !m.small() && m.encore == nil {
			clip = image.Rect(x, y, x+r.width, y+r.rows)
		}

		for i, p := range r.page.pictures {
			if r.sharp[i] {
				out = append(out, tea.Image{
					Image: p.image, X: x, Y: y + p.line - r.top, Width: p.cols, Height: p.rows, Clip: &clip,
				})
			}
		}
	}

	return out
}
