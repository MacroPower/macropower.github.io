package server

import (
	"log/slog"
	"maps"
	"net"
	"net/netip"
	"sync"
	"sync/atomic"
	"time"

	"charm.land/ssh"
	"golang.org/x/time/rate"

	gossh "golang.org/x/crypto/ssh"
)

const (
	// MaxChannels is how many sessions one connection can have open.
	maxChannels = 2

	// ChannelWait is how long a new session waits for one of the maxChannels
	// slots of its connection. A client can open its next session before the
	// server finishes the work of one that ended.
	channelWait = time.Second

	// MaxEnv and maxEnvSize limit the environment variables of a session,
	// which the ssh package keeps in memory.
	maxEnv     = 32
	maxEnvSize = 1024
)

// connLimit limits the open connections. A limit of zero is no limit.
type connLimit struct {
	byClient map[string]int // guarded by mu
	open     int            // guarded by mu
	mu       sync.Mutex

	total      int
	perAddress int
}

func (l *connLimit) add(client string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.total > 0 && l.open >= l.total || l.perAddress > 0 && l.byClient[client] >= l.perAddress {
		return false
	}

	if l.byClient == nil {
		l.byClient = map[string]int{}
	}

	l.open++
	l.byClient[client]++

	return true
}

func (l *connLimit) remove(client string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.open--
	l.byClient[client]--

	if l.byClient[client] == 0 {
		delete(l.byClient, client)
	}
}

// rateLimit limits how many sessions a client can start in a minute. A limit of
// zero is no limit.
type rateLimit struct {
	byClient map[string]*rate.Limiter // guarded by mu
	full     int                      // the size of byClient that starts a cleanup, guarded by mu
	mu       sync.Mutex

	perMinute int
}

func (l *rateLimit) allow(client string) bool {
	if l.perMinute == 0 {
		return true
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	if len(l.byClient) >= l.full {
		// A client that used nothing in the last minute is like a new one.
		maps.DeleteFunc(l.byClient, func(_ string, r *rate.Limiter) bool {
			return r.Tokens() >= float64(l.perMinute)
		})

		l.full = max(1024, 2*len(l.byClient))
	}

	if l.byClient == nil {
		l.byClient = map[string]*rate.Limiter{}
	}

	r := l.byClient[client]
	if r == nil {
		r = rate.NewLimiter(rate.Every(time.Minute/time.Duration(l.perMinute)), l.perMinute)
		l.byClient[client] = r
	}

	return r.Allow()
}

// countedConn calls closed the first time that it closes.
type countedConn struct {
	net.Conn
	closed func()
}

func (c countedConn) Close() error {
	c.closed()

	return c.Conn.Close() //nolint:wrapcheck // A pass-through wrapper.
}

// connState is what the server knows about a connection.
type connState struct {
	conn     net.Conn
	opened   time.Time
	drained  time.Time     // see [connState.drain], guarded by mu
	unused   *time.Timer   // closes the connection, and runs while sessions is 0
	trip     *roundTrip    // nil before the app starts, guarded by mu
	channels chan struct{} // holds one value for each open session
	client   string        // see [clientOf]

	mu       sync.Mutex
	sessions int // sessions that run, guarded by mu

	waiting atomic.Int32 // sessions that wait to send to channels
}

func newConnState(conn net.Conn, client string, unused *time.Timer) *connState {
	return &connState{
		conn:     conn,
		opened:   time.Now(),
		unused:   unused,
		client:   client,
		channels: make(chan struct{}, maxChannels),
	}
}

// acquire takes the slot of an open session. It waits up to channelWait for one,
// and reports false when none is free. The caller must release the slot.
func (c *connState) acquire() bool {
	select {
	case c.channels <- struct{}{}:
		return true
	default:
	}

	// Each session that waits uses memory, so refuse the others without a wait.
	defer c.waiting.Add(-1)

	if c.waiting.Add(1) > maxChannels {
		return false
	}

	select {
	case c.channels <- struct{}{}:
		return true
	case <-time.After(channelWait):
		return false
	}
}

// release frees the slot of a session after both sides closed it.
func (c *connState) release() { <-c.channels }

// begin counts a session that starts.
func (c *connState) begin() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.sessions++
	c.unused.Stop()
}

// end counts a session that began and now ends.
func (c *connState) end() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.sessions--

	if c.sessions == 0 {
		c.unused.Reset(max(unusedTimeout, time.Until(c.drained)))
	}
}

// drain keeps the connection open for at least d from now. A client can still
// hold output of a command that ended, and it loses that output when the
// connection closes.
func (c *connState) drain(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.drained = time.Now().Add(d)
}

type connStateKey struct{}

func stateOf(ctx ssh.Context) *connState {
	//nolint:errcheck,forcetypeassert // Server.connect sets the state of every connection.
	return ctx.Value(connStateKey{}).(*connState)
}

// clientOf returns the part of an address that the limits count as one client.
// It is the whole of an IPv4 address and the first 64 bits of an IPv6 address,
// because one IPv6 user has all the addresses that start with them.
func clientOf(addr net.Addr) string {
	port, err := netip.ParseAddrPort(addr.String())
	if err != nil {
		return addr.String()
	}

	ip := port.Addr().Unmap().WithZone("")
	if ip.Is4() {
		return ip.String()
	}

	return netip.PrefixFrom(ip, 64).Masked().String()
}

// connect returns nil, which closes the connection, when too many are open.
func (s *Server) connect(ctx ssh.Context, conn net.Conn) net.Conn {
	client := clientOf(conn.RemoteAddr())
	if !s.conns.add(client) {
		s.log.Info("connection refused", slog.String("reason", "too many connections"))

		return nil
	}

	// The handshake has a timeout of its own, so this one starts after it.
	unused := time.AfterFunc(handshakeTimeout+unusedTimeout, func() {
		s.log.Info("connection closed", slog.String("reason", "no session"))

		_ = conn.Close()
	})
	ctx.SetValue(connStateKey{}, newConnState(conn, client, unused))

	return countedConn{Conn: conn, closed: sync.OnceFunc(func() {
		unused.Stop()
		s.conns.remove(client)
	})}
}

// config returns the settings of the handshake of a connection.
func config(ctx ssh.Context) *gossh.ServerConfig {
	return &gossh.ServerConfig{
		// Any user gets in, so the first call is the end of the handshake.
		AuthLogCallback: func(gossh.ConnMetadata, string, error) {
			stateOf(ctx).unused.Reset(unusedTimeout)
		},
	}
}

// openSession handles a channel of type session, the only type that the
// server accepts.
func openSession(srv *ssh.Server, conn *gossh.ServerConn, ch gossh.NewChannel, ctx ssh.Context) {
	state := stateOf(ctx)
	if !state.acquire() {
		_ = ch.Reject(gossh.ResourceShortage, "too many sessions on this connection")
		return
	}

	defer state.release()

	ssh.DefaultSessionHandler(srv, conn, filteredChannel{ch}, ctx)
}

// filteredChannel refuses the requests that the ssh package would accept and
// that the app has no use for.
type filteredChannel struct{ gossh.NewChannel }

// Accept implements [gossh.NewChannel].
func (c filteredChannel) Accept() (gossh.Channel, <-chan *gossh.Request, error) {
	ch, in, err := c.NewChannel.Accept()
	if err != nil {
		return nil, nil, err //nolint:wrapcheck // A pass-through wrapper.
	}

	out := make(chan *gossh.Request)

	go func() {
		defer close(out)

		env, started := 0, false
		for req := range in {
			accept := true
			switch req.Type {
			case "auth-agent-req@openssh.com":
				accept = false
			case "env":
				env++
				accept = env <= maxEnv && len(req.Payload) <= maxEnvSize

			case "shell", "exec":
				started = true
			case "window-change":
				// The ssh package blocks on a new size until the handler
				// reads it, and the handler runs only after the start.
				accept = started
			}

			if !accept {
				_ = req.Reply(false, nil)
				continue
			}

			out <- req
		}
	}()

	return ch, out, nil
}
