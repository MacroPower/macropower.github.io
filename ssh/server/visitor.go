package server

import (
	"context"
	"time"

	"charm.land/ssh"

	gossh "golang.org/x/crypto/ssh"

	"github.com/MacroPower/macropower.github.io/ssh/visitor"
)

func factsOf(sess ssh.Session, term string) visitor.Facts {
	return visitor.New(sess.User(), sess.Context().ClientVersion(), term, keyExchange(connOf(sess.Context())))
}

func connOf(ctx ssh.Context) *gossh.ServerConn {
	//nolint:errcheck,forcetypeassert // The ssh package sets the value before it opens a session.
	return ctx.Value(ssh.ContextKeyConn).(*gossh.ServerConn)
}

// keyExchange returns the name of the negotiated algorithm. Only the inner
// connection knows it, because [gossh.ServerConn] does not have the method.
func keyExchange(conn *gossh.ServerConn) string {
	if c, ok := conn.Conn.(gossh.AlgorithmsConnMetadata); ok {
		return c.Algorithms().KeyExchange
	}

	return ""
}

// roundTrip is one measurement of the time that a message takes to the client
// and back. The sessions of a connection share it, so a client that does not
// answer blocks one goroutine and not one per session.
type roundTrip struct {
	done chan struct{} // closed after took is set
	took time.Duration
}

// measure starts the measurement. OpenSSH refuses the request, but the refusal
// also measures the time.
func measure(conn gossh.Conn) *roundTrip {
	r := &roundTrip{done: make(chan struct{})}

	go func() {
		begin := time.Now()

		_, _, err := conn.SendRequest("keepalive@openssh.com", true, nil)
		if err != nil {
			return
		}

		r.took = time.Since(begin)
		close(r.done)
	}()

	return r
}

// wait returns the time, or false when ctx ends before the client answers.
func (r *roundTrip) wait(ctx context.Context) (visitor.RoundTrip, bool) {
	select {
	case <-r.done:
		return visitor.RoundTrip(r.took), true
	case <-ctx.Done():
		return 0, false
	}
}

// roundTrip returns the measurement of the connection, which the first session
// with an app starts.
func (c *connState) roundTrip(conn gossh.Conn) *roundTrip {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.trip == nil {
		c.trip = measure(conn)
	}

	return c.trip
}
