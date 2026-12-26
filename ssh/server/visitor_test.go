package server_test

import (
	"fmt"
	"io"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	tea "charm.land/bubbletea/v2"
	gossh "golang.org/x/crypto/ssh"

	"github.com/MacroPower/macropower.github.io/ssh/visitor"
)

// guest is an app that shows its visitor and quits on any key.
type guest struct {
	visitor visitor.Facts
	trip    visitor.RoundTrip
}

func newGuest(v visitor.Facts) tea.Model { return guest{visitor: v} }

func (g guest) Init() tea.Cmd { return nil }

func (g guest) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case visitor.RoundTrip:
		g.trip = msg
	case tea.KeyPressMsg:
		return g, tea.Quit
	}

	return g, nil
}

func (g guest) View() tea.View {
	return tea.NewView(fmt.Sprintf("%s|%s|%s|%s|answered=%t.", g.visitor.User, g.visitor.Client, g.visitor.Terminal,
		g.visitor.KeyExchange, g.trip > 0))
}

func TestVisitor(t *testing.T) {
	t.Parallel()

	srv := start(t, newGuest)
	client, err := gossh.Dial("tcp", srv.addr, &gossh.ClientConfig{
		KeyExchanges:    []string{gossh.KeyExchangeMLKEM768X25519},
		User:            "secret-\x1b[2Juser",
		ClientVersion:   "SSH-2.0-Test_1.0 comment",
		HostKeyCallback: gossh.InsecureIgnoreHostKey(),
	})
	require.NoError(t, err)

	defer client.Close()

	// The second session on the connection shares the measurement.
	for range 2 {
		s := open(t, client)
		s.shows(t, "secret-[2Juser|Test_1.0|xterm-256color|mlkem768x25519-sha256|answered=")
		s.shows(t, "true.")
		s.press(t, "q")
		assert.Equal(t, 0, s.exit(t))
		assert.Contains(t, s.out.String(), "Thanks for visiting, secret-[2Juser. ")
	}

	srv.stop()
	assert.NotContains(t, srv.logs.String(), "secret")
	assert.NotContains(t, srv.logs.String(), "Test_1.0")
}

// A client that never answers the server still gets the app and can quit.
func TestSilentClient(t *testing.T) {
	t.Parallel()

	srv := start(t, newGuest)
	tcp, err := new(net.Dialer).DialContext(t.Context(), "tcp", srv.addr)
	require.NoError(t, err)

	conn, channels, requests, err := gossh.NewClientConn(tcp, srv.addr, &gossh.ClientConfig{
		User:            "secret-user",
		HostKeyCallback: gossh.InsecureIgnoreHostKey(),
	})
	require.NoError(t, err)

	defer conn.Close()

	ignored := make(chan string, 16)

	go func() {
		for r := range requests {
			ignored <- r.Type
		}
	}()
	go func() {
		for c := range channels {
			_ = c.Reject(gossh.Prohibited, "")
		}
	}()

	// NewClient answers the requests that it gets, so it gets none.
	none := make(chan *gossh.Request)
	defer close(none)

	client := gossh.NewClient(conn, nil, none)

	for range 2 {
		s := open(t, client)
		s.shows(t, "answered=false.")

		_, err = io.WriteString(s.in, "q")
		require.NoError(t, err)
		assert.Equal(t, 0, s.exit(t))
		assert.NotContains(t, s.out.String(), "true")
	}

	// The sessions of a connection ask only one time.
	select {
	case name := <-ignored:
		assert.Equal(t, "keepalive@openssh.com", name)
	case <-time.After(wait):
		t.Fatal("the server did not ask")
	}

	assert.Empty(t, ignored)
}
