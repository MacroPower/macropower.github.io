package clip

import (
	"bufio"
	"compress/flate"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"io"
	"time"
)

// The largest values that [Read] accepts.
const (
	maxSide   = 500
	maxFPS    = 60
	maxFrames = 10_000
	maxClips  = 16
)

// tolerance is how far a channel of a pixel can differ from what the screen
// shows before the cell changes. It hides the noise of a video, which would
// otherwise change most cells in every frame.
const tolerance = 12

var errFormat = errors.New("invalid clip")

// color has 5 bits of red, 6 bits of green, and 5 bits of blue.
type color uint16

func colorOf(r, g, b uint8) color {
	return color(r>>3)<<11 | color(g>>2)<<5 | color(b>>3)
}

func (c color) rgb() (uint8, uint8, uint8) {
	r, g, b := uint8(c>>11), uint8(c>>5&0x3f), uint8(c&0x1f)

	return r<<3 | r>>2, g<<2 | g>>4, b<<3 | b>>2
}

// near reports whether c shows a pixel well enough.
func (c color) near(r, g, b uint8) bool {
	cr, cg, cb := c.rgb()

	return apart(cr, r) <= tolerance && apart(cg, g) <= tolerance && apart(cb, b) <= tolerance
}

func apart(a, b uint8) uint8 { return max(a, b) - min(a, b) }

// cell is the two pixels of one character.
type cell struct{ top, bottom color }

// cellSize is how many bytes a stored cell takes.
const cellSize = 4

// Clip is a video without sound. It does not change, so players can share it.
//
// Create instances with [New] or [Read].
type Clip struct {
	// Each frame is a list of runs. A run is the number of cells to skip, the
	// number of cells that change, and those cells.
	frames [][]byte

	Cols, Rows int
	FPS        int
}

// New creates a new [Clip] of cols by rows cells from images of cols by 2*rows
// pixels.
func New(cols, rows, fps int, images []*image.RGBA) (*Clip, error) {
	c := &Clip{Cols: cols, Rows: rows, FPS: fps}
	shown := make([]cell, cols*rows)

	for n, img := range images {
		if img.Bounds() != image.Rect(0, 0, cols, 2*rows) {
			return nil, fmt.Errorf("%w: image %d has the bounds %v", errFormat, n, img.Bounds())
		}

		c.frames = append(c.frames, diff(shown, img, cols, n == 0))
	}

	err := c.check()
	if err != nil {
		return nil, err
	}

	return c, nil
}

// diff returns the frame that changes shown to img, and updates shown.
func diff(shown []cell, img *image.RGBA, cols int, all bool) []byte {
	var (
		out     = []byte{}
		run     []byte
		skip, n int
	)

	flush := func() {
		if n == 0 {
			return
		}

		out = binary.AppendUvarint(out, uint64(skip)) //nolint:gosec // Not negative.
		out = binary.AppendUvarint(out, uint64(n))    //nolint:gosec // Not negative.
		out = append(out, run...)
		run, skip, n = run[:0], 0, 0
	}

	for i := range shown {
		top := img.RGBAAt(i%cols, i/cols*2)
		bottom := img.RGBAAt(i%cols, i/cols*2+1)

		if !all && shown[i].top.near(top.R, top.G, top.B) && shown[i].bottom.near(bottom.R, bottom.G, bottom.B) {
			flush()

			skip++

			continue
		}

		shown[i] = cell{colorOf(top.R, top.G, top.B), colorOf(bottom.R, bottom.G, bottom.B)}
		run = binary.LittleEndian.AppendUint16(run, uint16(shown[i].top))
		run = binary.LittleEndian.AppendUint16(run, uint16(shown[i].bottom))
		n++
	}

	flush()

	return out
}

// Length returns how long the clip plays.
func (c *Clip) Length() time.Duration { return c.Start(len(c.frames)) }

// Start returns when frame n starts. It rounds up, so that [Clip.FrameAt] returns
// n at that time.
func (c *Clip) Start(n int) time.Duration {
	fps := time.Duration(c.FPS)

	return (time.Duration(n)*time.Second + fps - 1) / fps
}

// FrameAt returns the frame that shows after the clip played for d.
func (c *Clip) FrameAt(d time.Duration) int { return int(d * time.Duration(c.FPS) / time.Second) }

// check returns an error when a player could not play the clip.
func (c *Clip) check() error {
	if c.Cols < 1 || c.Cols > maxSide || c.Rows < 1 || c.Rows > maxSide || c.FPS < 1 || c.FPS > maxFPS {
		return fmt.Errorf("%w: %d by %d cells at %d frames a second", errFormat, c.Cols, c.Rows, c.FPS)
	}

	if len(c.frames) == 0 || len(c.frames) > maxFrames {
		return fmt.Errorf("%w: %d frames", errFormat, len(c.frames))
	}

	for n, f := range c.frames {
		if !c.valid(f) {
			return fmt.Errorf("%w: frame %d is damaged", errFormat, n)
		}
	}

	return nil
}

func (c *Clip) valid(frame []byte) bool {
	left := uint64(c.Cols * c.Rows) //nolint:gosec // The sides are positive.

	for len(frame) > 0 {
		skip, a := binary.Uvarint(frame)
		if a <= 0 || skip > left {
			return false
		}

		n, b := binary.Uvarint(frame[a:])
		if b <= 0 || n > left-skip || uint64(len(frame)-a-b) < n*cellSize { //nolint:gosec // Not negative.
			return false
		}

		left -= skip + n
		frame = frame[a+b+int(n)*cellSize:] //nolint:gosec // At most the number of cells.
	}

	return true
}

// Write stores clips in the format that [Read] reads.
func Write(w io.Writer, clips []*Clip) error {
	z, err := flate.NewWriter(w, flate.BestCompression)
	if err != nil {
		return fmt.Errorf("compress: %w", err)
	}

	head := binary.AppendUvarint(nil, uint64(len(clips)))
	for _, c := range clips {
		for _, n := range []int{c.Cols, c.Rows, c.FPS, len(c.frames)} {
			head = binary.AppendUvarint(head, uint64(n)) //nolint:gosec // Not negative.
		}

		for _, f := range c.frames {
			head = append(binary.AppendUvarint(head, uint64(len(f))), f...)
		}
	}

	_, err = z.Write(head)
	if err != nil {
		return fmt.Errorf("write clips: %w", err)
	}

	err = z.Close()
	if err != nil {
		return fmt.Errorf("write clips: %w", err)
	}

	return nil
}

// Read returns the clips that [Write] stored.
func Read(r io.Reader) ([]*Clip, error) {
	in := bufio.NewReader(flate.NewReader(r))

	count, err := readInt(in, maxClips)
	if err != nil {
		return nil, err
	}

	clips := make([]*Clip, count)
	for i := range clips {
		clips[i], err = readClip(in)
		if err != nil {
			return nil, fmt.Errorf("clip %d: %w", i, err)
		}
	}

	_, err = in.ReadByte()
	if !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%w: no end after the last clip", errFormat)
	}

	return clips, nil
}

func readClip(in *bufio.Reader) (*Clip, error) {
	var head [4]int

	for i, most := range [...]int{maxSide, maxSide, maxFPS, maxFrames} {
		n, err := readInt(in, most)
		if err != nil {
			return nil, err
		}

		head[i] = n
	}

	c := &Clip{Cols: head[0], Rows: head[1], FPS: head[2], frames: make([][]byte, head[3])}

	for i := range c.frames {
		// The runs of a frame take at most this much: every other cell changes,
		// and each run has two numbers of one byte or more.
		size, err := readInt(in, c.Cols*c.Rows*(cellSize+2*binary.MaxVarintLen16))
		if err != nil {
			return nil, err
		}

		c.frames[i] = make([]byte, size)

		_, err = io.ReadFull(in, c.frames[i])
		if err != nil {
			return nil, fmt.Errorf("read frame %d: %w", i, err)
		}
	}

	err := c.check()
	if err != nil {
		return nil, err
	}

	return c, nil
}

func readInt(in *bufio.Reader, most int) (int, error) {
	n, err := binary.ReadUvarint(in)
	if err != nil {
		return 0, fmt.Errorf("read number: %w", err)
	}

	if n > uint64(most) { //nolint:gosec // The limits are positive.
		return 0, fmt.Errorf("%w: %d is more than %d", errFormat, n, most)
	}

	return int(n), nil //nolint:gosec // At most the limit.
}
