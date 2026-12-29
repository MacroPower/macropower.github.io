package server

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"runtime/debug"
	"sync/atomic"
	"time"

	"charm.land/ssh"
	"github.com/charmbracelet/colorprofile"

	tea "charm.land/bubbletea/v2"
	bm "charm.land/wish/v2/bubbletea"
	uv "github.com/charmbracelet/ultraviolet"

	"github.com/MacroPower/macropower.github.io/ssh/visitor"
)

// A client can claim any window size and change it at any rate, and the app
// draws every cell each time.
const (
	maxWidth  = 300
	maxHeight = 100

	// ResizeDelay is the least time between two sizes that the app gets.
	resizeDelay = 100 * time.Millisecond
)

// What a visitor reads when the server refuses or ends a session.
const (
	msgRate     = "You started too many sessions. Try again in a minute."
	msgCommand  = "This server does not run commands. Connect without one to read the site."
	msgCommands = "The site gets too many commands right now. Try again in a minute."
	msgTerminal = "This site needs a terminal. Connect again with ssh -t."
	msgFull     = "The site has too many visitors right now. Try again in a few minutes."
	msgStopping = "The server is restarting. Connect again in a minute."
	msgIdle     = "The session ended because it was idle. Connect again to continue."
	msgTimeout  = "The session reached its time limit. Connect again to continue."
	msgBroken   = "The site had a problem. Connect again to continue."
)

// The reasons that the server ends a running session.
var (
	errIdle    = errors.New("idle")
	errTimeout = errors.New("time limit")
	errClosed  = errors.New("disconnected")
)

// handle runs one session from start to exit.
func (s *Server) handle(sess ssh.Session) {
	state := stateOf(sess.Context())
	state.begin()

	defer state.end()

	pty, windows, hasTerminal := sess.Pty()

	// The ssh package blocks on a new window size until something reads it,
	// so read all of them until the session closes.
	resize := make(chan *tea.Program, 1)
	go forwardSizes(windows, resize)

	defer func() {
		if r := recover(); r != nil {
			s.log.Error("session panicked",
				slog.Any("panic", r),
				slog.String("stack", string(debug.Stack())),
			)
			refuse(sess, msgBroken)
		}
	}()

	if !s.rate.allow(state.client) {
		s.log.Info("session refused", slog.String("reason", "rate limit"))
		refuse(sess, msgRate)

		return
	}

	if sess.RawCommand() != "" {
		s.runCommand(sess)

		return
	}

	if !hasTerminal {
		s.log.Info("session refused", slog.String("reason", "no terminal"))
		refuse(sess, msgTerminal)

		return
	}

	active, ok := s.admit(sess)
	if !ok {
		return
	}

	defer s.release()

	log := s.log.With(slog.Int64("session", s.lastID.Add(1)))
	log.Info("session started",
		slog.Int("active", active),
		slog.Int("width", pty.Window.Width),
		slog.Int("height", pty.Window.Height),
	)

	facts := factsOf(sess, pty.Term)
	start := time.Now()
	app, err := s.run(sess, facts, resize)
	took := time.Since(start)
	log = log.With(slog.Duration("duration", took.Round(time.Millisecond)))

	// The terminal is back to normal here, so the message remains on it.
	switch {
	case err == nil:
		log.Info("session ended", slog.String("reason", "quit"))

		if msg := refusal(app); msg != "" {
			refuse(sess, msg)
		} else {
			tell(sess, farewell(facts.User, took, postsRead(app)))
		}

	case errors.Is(err, errStopped):
		log.Info("session ended", slog.Any("reason", err))
		tell(sess, msgStopping)

	case errors.Is(err, errIdle):
		log.Info("session ended", slog.Any("reason", err))
		tell(sess, msgIdle)

	case errors.Is(err, errTimeout):
		log.Info("session ended", slog.Any("reason", err))
		tell(sess, msgTimeout)

	case errors.Is(err, errClosed), errors.Is(err, context.Canceled):
		log.Info("session ended", slog.Any("reason", errClosed))
	default:
		log.Error("session ended", slog.Any("reason", err))
		refuse(sess, msgBroken)
	}

	_ = sess.Exit(0)
}

// admit takes a slot for sess, and returns how many slots are in use. It refuses
// the session and reports false when there is none. The caller must release the
// slot.
func (s *Server) admit(sess ssh.Session) (int, bool) {
	active, err := s.acquire()
	if err == nil {
		return active, true
	}

	s.log.Info("session refused",
		slog.Any("reason", err),
		slog.Int("active", active),
	)

	if errors.Is(err, errFull) {
		refuse(sess, msgFull)
	} else {
		refuse(sess, msgStopping)
	}

	return active, false
}

// run runs the app until the visitor quits, or until something else ends the
// session, which returns an error. It returns the app that the visitor quit.
func (s *Server) run(sess ssh.Session, facts visitor.Facts, resize chan<- *tea.Program) (tea.Model, error) {
	ctx, end := context.WithCancelCause(sess.Context())
	defer end(nil)
	defer context.AfterFunc(s.stopping, func() { end(errStopped) })()

	left := time.Until(stateOf(sess.Context()).opened.Add(s.sessionTimeout))

	defer time.AfterFunc(left, func() { end(errTimeout) }).Stop()

	// The measurement starts before the app draws, so that the first screen
	// does not delay the answer.
	trip := stateOf(sess.Context()).roundTrip(connOf(sess.Context()))
	pty, _, _ := sess.Pty()
	size := clamp(pty.Window)

	// When the program last asked the terminal a question, in nanoseconds.
	var asked atomic.Int64

	asked.Store(time.Now().UnixNano())

	model := newPacedModel(s.newModel(facts))
	defer closeApp(model)

	out := &output{ctx: ctx, w: sess}

	var p *tea.Program

	p = tea.NewProgram(model, append(bm.MakeOptions(sess),
		tea.WithContext(ctx),
		tea.WithoutSignalHandler(),
		tea.WithWindowSize(size.Width, size.Height),
		tea.WithInput(blockingReader{ctx}),
		tea.WithOutput(out),
		tea.WithFilter(func(_ tea.Model, msg tea.Msg) tea.Msg {
			switch msg := msg.(type) {
			case tea.SuspendMsg:
				// A session has no shell to return to.
				return tea.ResumeMsg{}
			case tea.ColorProfileMsg:
				// Bubble Tea draws only the cells that change, so the cells
				// on the screen keep their old colors until a clear.
				if msg.Profile == colorprofile.TrueColor {
					go p.Send(tea.ClearScreen())
				}

			case tea.WindowSizeMsg:
				// After the check for pictures, Bubble Tea asks for the size of
				// a cell with every new size.
				asked.Store(time.Now().UnixNano())
			}

			return msg
		}),
	)...)

	resize <- p

	idle := newIdleTimer(s.idleTimeout,
		func(left time.Duration) {
			asked.Store(time.Now().UnixNano())
			p.Send(evictionNotice(left)())
		},
		func() { end(errIdle) },
	)
	defer idle.stop()

	answered := make(chan struct{}, 1)

	go func() {
		forwardInput(sess, pty.Term, p, idle.reset, answered)
		end(errClosed)
	}()
	go askTrueColor(p)
	go func() {
		if d, ok := trip.wait(ctx); ok {
			p.Send(d)
		}
	}()

	_, err := p.Run()

	out.release()

	if ctx.Err() == nil && time.Since(time.Unix(0, asked.Load())) < replyWindow {
		discardReplies(ctx, sess, answered)
	}

	if err == nil || errors.Is(err, tea.ErrInterrupted) {
		return model.app, nil
	}

	if errors.Is(err, tea.ErrProgramPanic) {
		return nil, fmt.Errorf("run app: %w", err)
	}

	cause := context.Cause(ctx)
	if cause != nil {
		return nil, cause //nolint:wrapcheck // The log shows the cause as the reason.
	}

	return nil, fmt.Errorf("run app: %w", err)
}

// closeApp closes an app that implements [io.Closer].
func closeApp(m *pacedModel) {
	if c, ok := m.app.(io.Closer); ok {
		_ = c.Close() //nolint:errcheck // The session has ended.
	}
}

// blockingReader is the input of a program that gets its events from
// [forwardInput]. Bubble Tea asks the terminal about its features only when the
// program has an input.
type blockingReader struct{ ctx context.Context }

// Read implements [io.Reader].
func (r blockingReader) Read([]byte) (int, error) {
	<-r.ctx.Done()

	return 0, io.EOF
}

// forwardInput sends the input of a session to p until the client closes it.
// The reader of Bubble Tea blocks forever on input that arrives as the program
// ends, but this one discards it. It calls active for each event that
// [isActivity] accepts. An answer to [discardReplies] sends to answered.
func forwardInput(in io.Reader, term string, p *tea.Program, active func(), answered chan<- struct{}) {
	events := make(chan uv.Event)
	go func() {
		defer close(events)

		//nolint:errcheck // An error ends the input, as a close by the client does.
		_ = uv.NewTerminalReader(in, term).StreamEvents(context.Background(), events)
	}()

	var name string

	for ev := range events {
		if isActivity(ev) {
			active()
		}

		switch ev := ev.(type) {
		case uv.WindowSizeEvent:
			// A report in the input would avoid the limits on the size.
		case uv.CellSizeEvent, uv.PixelSizeEvent:
			// Bubble Tea draws a picture with as many pixels as these reports
			// give, so a client could make it use all of the memory. Without
			// them, it takes a cell as 10 by 20 pixels.
		case uv.TerminalVersionEvent:
			// A terminal has one name. With a changed name, a client could switch
			// the protocol of the pictures and get one again after each key.
			if name == "" {
				name = ev.Name
			}

			if ev.Name == name {
				p.Send(ev)
			}

		case uv.UnknownCsiEvent:
			if ev != lastReply {
				p.Send(ev)

				continue
			}

			select {
			case answered <- struct{}{}:
			default:
			}

		default:
			p.Send(ev)
		}
	}
}

// The last question to the terminal is for its status. Bubble Tea never asks
// it, so no answer to an earlier question looks the same.
const (
	lastQuestion = "\x1b[5n"
	lastReply    = "\x1b[0n"
)

// A terminal answers the questions that the program asks at its start, with the
// notice of the idle timeout, and after a change of the window size. After
// replyWindow the answers have arrived, also those to the check for pictures,
// which starts after the first answer. DrainTimeout is how long to wait for them
// when the program ends earlier.
const (
	replyWindow  = 2 * time.Second
	drainTimeout = 500 * time.Millisecond
)

// discardReplies waits for the answers that are still on their way, because the
// terminal types them into the shell of the visitor when they arrive after the
// session. It asks lastQuestion. Terminals answer in order, so that answer is
// the last one.
func discardReplies(ctx context.Context, sess io.Writer, answered <-chan struct{}) {
	_, err := io.WriteString(sess, lastQuestion)
	if err != nil {
		return
	}

	select {
	case <-answered:
	case <-ctx.Done():
	case <-time.After(drainTimeout):
	}
}

// askTrueColor asks the terminal whether it shows 24-bit color. SSH clients do
// not send the COLORTERM variable that says so, and without it Bubble Tea
// reduces the colors of the app to 256.
func askTrueColor(p *tea.Program) {
	for _, name := range []string{"RGB", "Tc"} {
		p.Send(tea.RequestCapability(name)())
	}
}

// forwardSizes sends the window size to the program that it receives. When the
// size changes faster than resizeDelay, the program gets only the last one.
func forwardSizes(windows <-chan ssh.Window, programs <-chan *tea.Program) {
	if windows == nil {
		return
	}

	var (
		p       *tea.Program
		last    ssh.Window
		changed bool
		sent    time.Time
		due     <-chan time.Time // not nil while a size waits
	)

	for {
		select {
		case p = <-programs:
		case <-due:
			due, changed, sent = nil, false, time.Now()

			p.Send(clamp(last))

		case w, ok := <-windows:
			if !ok {
				return
			}

			last, changed = w, true
		}

		if p != nil && changed && due == nil {
			due = time.After(time.Until(sent.Add(resizeDelay)))
		}
	}
}

func clamp(w ssh.Window) tea.WindowSizeMsg {
	return tea.WindowSizeMsg{Width: min(w.Width, maxWidth), Height: min(w.Height, maxHeight)}
}

// tell prints one line to the visitor, who might be gone.
func tell(w io.Writer, msg string) {
	fmt.Fprintln(w, msg) //nolint:errcheck // A visitor who is gone reads nothing.
}

// refuse prints one line and ends the session with a nonzero exit status.
func refuse(sess ssh.Session, msg string) {
	tell(sess.Stderr(), msg)

	_ = sess.Exit(1)
}
