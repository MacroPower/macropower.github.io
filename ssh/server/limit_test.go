package server

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/charmbracelet/colorprofile"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	tea "charm.land/bubbletea/v2"
	gossh "golang.org/x/crypto/ssh"

	"github.com/MacroPower/macropower.github.io/ssh/visitor"
)

type address string

func (address) Network() string  { return "tcp" }
func (a address) String() string { return string(a) }

func TestClientOf(t *testing.T) {
	t.Parallel()

	tcs := map[string]struct{ addr, want string }{
		"IPv4":             {"192.0.2.7:50000", "192.0.2.7"},
		"IPv4 in IPv6":     {"[::ffff:192.0.2.7]:50000", "192.0.2.7"},
		"IPv6":             {"[2001:db8:1:2:3:4:5:6]:50000", "2001:db8:1:2::/64"},
		"IPv6 with a zone": {"[fe80::1%eth0]:50000", "fe80::/64"},
		"not an address":   {"pipe", "pipe"},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, clientOf(address(tc.addr)))
		})
	}
}

func TestRateLimitForgetsClients(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		l := &rateLimit{perMinute: 2}
		assert.True(t, l.allow("a"))
		assert.True(t, l.allow("a"))
		assert.False(t, l.allow("a"))
		assert.True(t, l.allow("b"))
		time.Sleep(30 * time.Second)
		assert.True(t, l.allow("a"))
		assert.False(t, l.allow("a"))

		for i := range 5000 {
			assert.True(t, l.allow(fmt.Sprint(i)))
		}

		time.Sleep(time.Minute)

		for i := range 5000 {
			l.allow(fmt.Sprint("later", i))
		}

		assert.LessOrEqual(t, len(l.byClient), 8000)
	})

	none := &rateLimit{}
	for range 100 {
		assert.True(t, none.allow("a"))
	}
}

func TestConnStateClosesUnusedConnections(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		var closed atomic.Bool

		c := &connState{unused: time.AfterFunc(unusedTimeout, func() { closed.Store(true) })}
		time.Sleep(unusedTimeout / 2)
		c.begin()
		c.begin()
		c.end()
		time.Sleep(time.Hour)
		assert.False(t, closed.Load(), "a session runs")
		c.end()
		time.Sleep(unusedTimeout / 2)
		assert.False(t, closed.Load(), "the client can start another session")
		time.Sleep(unusedTimeout)
		assert.True(t, closed.Load())
	})
}

// lateConn is an end of a [net.Pipe] whose writes do not wait for the reader.
// Both sides of a handshake write before they read.
type lateConn struct {
	net.Conn
	out chan []byte
}

func newLateConn(t *testing.T, c net.Conn) lateConn {
	t.Helper()

	l := lateConn{Conn: c, out: make(chan []byte, 64)}

	go func() {
		for {
			select {
			case p := <-l.out:
				_, _ = c.Write(p) //nolint:errcheck // The other end can close first.
			case <-t.Context().Done():
				return
			}
		}
	}()

	return l
}

func (l lateConn) Write(p []byte) (int, error) {
	l.out <- bytes.Clone(p)

	return len(p), nil
}

// A command can end before the client has passed its output on.
func TestConnectionAfterACommand(t *testing.T) {
	t.Parallel()

	key, err := HostKey(filepath.Join(t.TempDir(), "host"))
	require.NoError(t, err)

	tcs := map[string]struct {
		command string
		want    time.Duration
	}{
		"command": {command: "cv", want: commandTimeout},
		"refusal": {want: unusedTimeout}, // no terminal
	}

	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				s := New(key, nil, WithCommands(func(string, int, colorprofile.Profile) ([]byte, bool) {
					return []byte("output"), true
				}))
				near, far := net.Pipe()

				go s.ssh.HandleConn(far)

				conn, chans, reqs, err := gossh.NewClientConn(
					newLateConn(t, near),
					"",
					&gossh.ClientConfig{HostKeyCallback: gossh.InsecureIgnoreHostKey()},
				)
				require.NoError(t, err)

				client := gossh.NewClient(conn, chans, reqs)

				sess, err := client.NewSession()
				require.NoError(t, err)

				if tc.command == "" {
					require.NoError(t, sess.Shell())
					require.Error(t, sess.Wait())
				} else {
					require.NoError(t, sess.Run(tc.command))
				}

				ended := time.Now()

				_ = client.Wait() //nolint:errcheck // The server closes the connection, which is an error.

				assert.Equal(t, tc.want, time.Since(ended))
			})
		})
	}
}

// quitter is an app that quits on q.
type quitter struct{}

func (quitter) Init() tea.Cmd  { return nil }
func (quitter) View() tea.View { return tea.NewView("ready") }

func (q quitter) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyPressMsg); ok && k.String() == "q" {
		return q, tea.Quit
	}

	return q, nil
}

// Input that arrives as a program ends must not leave a goroutine behind. The
// test counts goroutines, so it does not run beside others.
func TestNoLeaks(t *testing.T) { //nolint:paralleltest // see above
	key, err := HostKey(filepath.Join(t.TempDir(), "host"))
	require.NoError(t, err)

	ln, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)

	go func() { done <- New(key, func(visitor.Facts) tea.Model { return quitter{} }).Serve(ctx, ln) }()

	visit := func() {
		client, err := gossh.Dial(
			"tcp",
			ln.Addr().String(),
			&gossh.ClientConfig{HostKeyCallback: gossh.InsecureIgnoreHostKey()},
		)
		require.NoError(t, err)

		defer client.Close()

		sess, err := client.NewSession()
		require.NoError(t, err)
		require.NoError(t, sess.RequestPty("xterm", 24, 80, nil))

		in, err := sess.StdinPipe()
		require.NoError(t, err)
		require.NoError(t, sess.Shell())

		_, err = io.WriteString(in, "q"+strings.Repeat("j", 100)+"\x1b[?62c")
		require.NoError(t, err)
		require.NoError(t, sess.Wait())
	}
	visit()

	before := runtime.NumGoroutine()

	for range 20 {
		visit()
	}

	assert.Eventually(t, func() bool { return runtime.NumGoroutine() <= before+3 }, 10*time.Second, 20*time.Millisecond,
		"%d goroutines before", before)
	cancel()
	require.NoError(t, <-done)
}
