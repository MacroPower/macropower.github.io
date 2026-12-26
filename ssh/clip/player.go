package clip

import (
	"encoding/binary"
	"strconv"

	"github.com/charmbracelet/x/ansi"
)

// Player draws one [Clip] from start to end.
//
// Create instances with [NewPlayer].
type Player struct {
	clip    *Clip
	cells   []cell
	changed []bool // the cells that the screen does not show
	next    int    // the first frame that cells does not hold
}

// NewPlayer creates a new [Player] at the start of c.
func NewPlayer(c *Clip) *Player {
	p := &Player{clip: c, cells: make([]cell, c.Cols*c.Rows), changed: make([]bool, c.Cols*c.Rows)}
	p.Redraw()

	return p
}

// Clip returns the clip that p plays.
func (p *Player) Clip() *Clip { return p.clip }

// Seek moves forward to frame n. It does nothing when p is there or later.
func (p *Player) Seek(n int) {
	for ; p.next <= n && p.next < len(p.clip.frames); p.next++ {
		p.apply(p.clip.frames[p.next])
	}
}

func (p *Player) apply(frame []byte) {
	for at := 0; len(frame) > 0; {
		skip, a := binary.Uvarint(frame)
		n, b := binary.Uvarint(frame[a:])
		frame = frame[a+b:]
		at += int(skip) //nolint:gosec // Clip.check limits it.

		for range n {
			p.cells[at] = cell{
				top:    color(binary.LittleEndian.Uint16(frame)),
				bottom: color(binary.LittleEndian.Uint16(frame[2:])),
			}
			p.changed[at] = true
			frame = frame[cellSize:]
			at++
		}
	}
}

// Redraw makes the next [Player.Paint] draw every cell.
func (p *Player) Redraw() {
	for i := range p.changed {
		p.changed[i] = true
	}
}

// Paint returns the escape codes that draw the cells that changed after the
// last call. The top left cell of the clip is at column left and row top of
// the screen, from 0. With few, it mixes the colors from the palette of 256.
func (p *Player) Paint(left, top int, few bool) string {
	var (
		out    []byte
		pen    cell
		inked  bool
		cursor = -1 // the cell that the cursor is on
		put    = appendColor
	)

	if few {
		put = func(out []byte, start string, c color) []byte {
			return appendPaletteColor(out, start, uint8(c)) //nolint:gosec // From paletteColor.
		}
	}

	for i, changed := range p.changed {
		if !changed {
			continue
		}

		p.changed[i] = false

		x, y := i%p.clip.Cols, i/p.clip.Cols
		if i != cursor || x == 0 {
			out = append(out, ansi.CursorPosition(left+x+1, top+y+1)...)
		}

		c := p.cells[i]
		if few {
			// The pen holds colors of the palette here.
			c.top, c.bottom = color(paletteColor(c.top, x, 2*y)), color(paletteColor(c.bottom, x, 2*y+1))
		}

		if !inked || c.top != pen.top {
			out = put(out, "\x1b[38;", c.top)
		}

		if !inked || c.bottom != pen.bottom {
			out = put(out, "\x1b[48;", c.bottom)
		}

		out = append(out, "▀"...)
		pen, inked, cursor = c, true, i+1
	}

	if out == nil {
		return ""
	}

	// The terminal shows the whole frame at once.
	return ansi.SetModeSynchronizedOutput + string(out) + ansi.ResetStyle + ansi.ResetModeSynchronizedOutput
}

// appendPaletteColor appends the code for a color of the palette of 256.
func appendPaletteColor(out []byte, start string, c uint8) []byte {
	out = append(out, start...)
	out = append(out, "5;"...)
	out = strconv.AppendUint(out, uint64(c), 10)

	return append(out, 'm')
}

func appendColor(out []byte, start string, c color) []byte {
	r, g, b := c.rgb()

	out = append(out, start...)
	out = append(out, "2;"...)
	out = strconv.AppendUint(out, uint64(r), 10)
	out = append(out, ';')
	out = strconv.AppendUint(out, uint64(g), 10)
	out = append(out, ';')
	out = strconv.AppendUint(out, uint64(b), 10)

	return append(out, 'm')
}
