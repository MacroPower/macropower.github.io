package server

import (
	"bytes"
	"context"
	"io"

	"github.com/charmbracelet/x/ansi"
)

// output is the output of a program that ends when its context does. In that
// case, Bubble Tea leaves the alternate screen before it writes the text of
// [tea.Raw] that it still holds. That text then lands on the normal screen of
// the visitor. To change the order, this writer holds the write that leaves the
// alternate screen until [output.release].
type output struct {
	ctx  context.Context // the context of the program
	w    io.Writer
	held []byte
}

// Write implements [io.Writer]. Bubble Tea leaves the alternate screen in one
// write, which also resets the other modes of the terminal.
func (o *output) Write(p []byte) (int, error) {
	if o.ctx.Err() != nil && bytes.Contains(p, []byte(ansi.ResetModeAltScreenSaveCursor)) {
		o.held = append(o.held, p...)

		return len(p), nil
	}

	return o.w.Write(p) //nolint:wrapcheck // A pass-through wrapper.
}

// release writes what the writer holds. The caller must call it after the
// program ends.
func (o *output) release() {
	if len(o.held) == 0 {
		return
	}

	_, _ = o.w.Write(o.held) //nolint:errcheck // The visitor might have disconnected.
	o.held = nil
}
