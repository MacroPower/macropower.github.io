package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"charm.land/ssh"
	"golang.org/x/time/rate"

	tea "charm.land/bubbletea/v2"
	gossh "golang.org/x/crypto/ssh"

	"github.com/MacroPower/macropower.github.io/ssh/visitor"
)

const (
	// HandshakeTimeout includes the time in which a new visitor compares the
	// host key and accepts it.
	handshakeTimeout = 2 * time.Minute

	// UnusedTimeout is how long a connection can remain open without a
	// session.
	unusedTimeout = 30 * time.Second

	// ConnectionGrace is how much later the connection timeouts run than the
	// session timeouts, because they do not restore the terminal. They end
	// connections that stop reading.
	connectionGrace = 30 * time.Second

	// ShutdownTimeout is how long a shutdown waits for the sessions to restore
	// their terminals, and hangupTimeout is how long it then waits for the
	// clients to disconnect.
	shutdownTimeout = 5 * time.Second
	hangupTimeout   = time.Second

	// Version is a hidden message for visitors who run ssh -v, so the command
	// that it names must exist in the app. RFC 4253 allows only printable
	// ASCII without spaces or minus signs.
	version = "jacobcolvin.com_try_colon_events"
)

// Server serves the app over SSH.
//
// Create instances with [New].
type Server struct {
	newModel func(visitor.Facts) tea.Model
	command  CommandFunc   // nil refuses every command
	commands *rate.Limiter // shared by all visitors
	log      *slog.Logger
	ssh      *ssh.Server

	stopping context.Context // done when the server shuts down
	stop     context.CancelFunc

	rate  rateLimit
	conns connLimit

	commandTimeout time.Duration
	idleTimeout    time.Duration
	sessionTimeout time.Duration
	maxSessions    int
	lastID         atomic.Int64

	sessions sync.WaitGroup
	mu       sync.Mutex
	active   int  // guarded by mu
	stopped  bool // guarded by mu
}

// Option configures a [Server]. The options are:
//   - [WithIdleTimeout]
//   - [WithSessionTimeout]
//   - [WithMaxSessions]
//   - [WithRateLimit]
//   - [WithCommands]
//   - [WithLogger]
type Option func(*Server)

// WithIdleTimeout returns an [Option] that sets how long a session can go
// without a key, a mouse event, a paste, or a return to its window. The default
// is 30 minutes. One minute before the end, or at half of a time shorter than
// two minutes, the server sends a desktop notification to a visitor who looks
// at another window.
func WithIdleTimeout(d time.Duration) Option { return func(s *Server) { s.idleTimeout = d } }

// WithSessionTimeout returns an [Option] that sets how long a connection can
// last. The default is 4 hours.
func WithSessionTimeout(d time.Duration) Option { return func(s *Server) { s.sessionTimeout = d } }

// WithMaxSessions returns an [Option] that sets how many sessions can be open
// at the same time. The default is 100.
func WithMaxSessions(n int) Option { return func(s *Server) { s.maxSessions = n } }

// WithRateLimit returns an [Option] that sets how many sessions one address
// can start in a minute. The default is 30. Zero turns off every limit per
// address, which suits a server behind a proxy that hides the addresses. The
// IPv6 addresses with the same first 64 bits count as one address.
func WithRateLimit(perMinute int) Option { return func(s *Server) { s.rate.perMinute = perMinute } }

// WithCommands returns an [Option] that sets what answers the commands of
// visitors. Without it, the server refuses commands.
func WithCommands(f CommandFunc) Option { return func(s *Server) { s.command = f } }

// WithLogger returns an [Option] that sets the logger. The default is
// [slog.Default].
func WithLogger(l *slog.Logger) Option { return func(s *Server) { s.log = l } }

// New creates a new [Server] that identifies itself with key and calls
// newModel to create the app of each session. The app gets a
// [visitor.RoundTrip] when the client answers the server. It can implement
// [PostCounter], [Refuser], and [io.Closer] to learn that the session ended.
// The app must set ReportFocus in its [tea.View], because without it the notice
// of the idle timeout also shows to a visitor who looks at the app.
func New(key gossh.Signer, newModel func(visitor.Facts) tea.Model, opts ...Option) *Server {
	s := &Server{
		newModel:       newModel,
		log:            slog.Default(),
		idleTimeout:    30 * time.Minute,
		sessionTimeout: 4 * time.Hour,
		maxSessions:    100,
		rate:           rateLimit{perMinute: 30},
		commands:       rate.NewLimiter(rate.Every(commandEvery), commandBurst),
		commandTimeout: commandTimeout,
	}
	for _, opt := range opts {
		opt(s)
	}

	s.stopping, s.stop = context.WithCancel(context.Background())
	// Allow more connections than sessions, so that a visitor can read why the
	// server refuses the session.
	s.conns.total = 2*s.maxSessions + 8
	if s.rate.perMinute > 0 {
		s.conns.perAddress = s.maxSessions/4 + 8
	}

	s.ssh = &ssh.Server{
		Version:          version,
		HostSigners:      []ssh.Signer{key},
		Handler:          s.handle,
		ConnCallback:     s.connect,
		HandshakeTimeout: handshakeTimeout,

		ServerConfigCallback: config,
		IdleTimeout:          s.idleTimeout + connectionGrace,
		MaxTimeout:           s.sessionTimeout + connectionGrace,
		// Maps that are not nil keep out the handlers that a dependency adds
		// to the defaults of the ssh package.
		ChannelHandlers:   map[string]ssh.ChannelHandler{"session": openSession},
		RequestHandlers:   map[string]ssh.RequestHandler{},
		SubsystemHandlers: map[string]ssh.SubsystemHandler{},
	}

	return s
}

// Serve accepts connections on ln until ctx is done. It then ends every
// session, closes ln, and returns nil.
func (s *Server) Serve(ctx context.Context, ln net.Listener) error {
	served := make(chan error, 1)
	go func() { served <- s.ssh.Serve(ln) }()

	select {
	case err := <-served:
		return fmt.Errorf("accept connections: %w", err)
	case <-ctx.Done():
	}

	s.mu.Lock()

	s.stopped = true
	s.log.InfoContext(ctx, "server stopping", slog.Int("active", s.active))
	s.mu.Unlock()
	s.stop()

	_ = ln.Close()

	ended := make(chan struct{})
	go func() {
		s.sessions.Wait()
		close(ended)
	}()

	select {
	case <-ended:
	case <-time.After(shutdownTimeout):
		s.log.WarnContext(ctx, "sessions did not end in time")
	}

	hangup, cancel := context.WithTimeout(context.WithoutCancel(ctx), hangupTimeout)
	defer cancel()

	if s.ssh.Shutdown(hangup) != nil {
		_ = s.ssh.Close()
	}

	<-served //nolint:errcheck // Closing the listener causes this error.

	return nil
}

var (
	errFull    = errors.New("too many sessions")
	errStopped = errors.New("server is stopping")
)

// acquire takes one of the session slots and returns how many are in use. The
// caller must release the slot when the error is nil.
func (s *Server) acquire() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	switch {
	case s.stopped:
		return s.active, errStopped
	case s.active >= s.maxSessions:
		return s.active, errFull
	}

	s.active++
	s.sessions.Add(1)

	return s.active, nil
}

func (s *Server) release() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.active--
	s.sessions.Done()
}
