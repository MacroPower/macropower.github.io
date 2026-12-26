package server

import (
	"io"
	"log/slog"
	"time"

	"charm.land/ssh"
	"github.com/charmbracelet/colorprofile"
)

const (
	// CommandEvery and commandBurst limit how often all visitors together can
	// run a command. One connection can run any number of commands, so limits on
	// connections do not help, and the server might not see addresses.
	commandEvery = time.Second
	commandBurst = 60

	// CommandTimeout is how long a client can take to receive the output. The
	// connection also remains open for that long after the command, because
	// the client can still hold output that it did not pass on.
	commandTimeout = time.Minute

	// DefaultWidth is the width of a terminal that does not tell its size.
	defaultWidth = 80
)

// CommandFunc returns what a command prints, and whether the command succeeded.
// The output of a command that failed is for the standard error.
//
// Line is the command as the client sent it, so it can hold any bytes. Width
// counts the columns of the terminal, and is 0 for a session without one. Then
// colors is [colorprofile.NoTTY], which stands for output without escape
// codes.
type CommandFunc func(line string, width int, colors colorprofile.Profile) ([]byte, bool)

// runCommand answers a session that has a command. It takes a slot, as the app
// does.
func (s *Server) runCommand(sess ssh.Session) {
	if s.command == nil {
		s.log.Info("session refused", slog.String("reason", "command"))
		refuse(sess, msgCommand)

		return
	}

	if !s.commands.Allow() {
		s.log.Info("session refused", slog.String("reason", "too many commands"))
		refuse(sess, msgCommands)

		return
	}

	_, ok := s.admit(sess)
	if !ok {
		return
	}

	defer s.release()

	// A write to a client that stops reading ends only with its connection.
	state := stateOf(sess.Context())
	defer time.AfterFunc(s.commandTimeout, func() { _ = state.conn.Close() }).Stop()

	width, colors := 0, colorprofile.NoTTY
	if pty, _, ok := sess.Pty(); ok {
		width = clamp(pty.Window).Width
		if width <= 0 {
			width = defaultWidth
		}

		colors = colorprofile.Env(append(sess.Environ(), "TERM="+pty.Term))
	}

	start := time.Now()
	out, ok := s.command(sess.RawCommand(), width, colors)

	w, status := io.Writer(sess), 0
	if !ok {
		w, status = sess.Stderr(), 1
	}

	_, err := w.Write(out)
	s.log.Info("command ended",
		slog.Int("status", status),
		slog.Bool("sent", err == nil),
		slog.Duration("duration", time.Since(start).Round(time.Millisecond)),
	)

	state.drain(s.commandTimeout)

	_ = sess.Exit(status)
}
