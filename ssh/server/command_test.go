package server

import (
	"context"
	"net"
	"path/filepath"
	"testing"
	"time"

	"github.com/charmbracelet/colorprofile"
	"github.com/stretchr/testify/require"

	gossh "golang.org/x/crypto/ssh"
)

// A client that does not read the output must not keep its slot.
func TestCommandTimeout(t *testing.T) {
	t.Parallel()

	key, err := HostKey(filepath.Join(t.TempDir(), "host"))
	require.NoError(t, err)

	// The output is larger than the window of the client.
	s := New(key, nil, WithCommands(func(string, int, colorprofile.Profile) ([]byte, bool) {
		return make([]byte, 8<<20), true
	}))
	s.commandTimeout = 200 * time.Millisecond

	ln, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)

	go func() { done <- s.Serve(ctx, ln) }()

	client, err := gossh.Dial(
		"tcp",
		ln.Addr().String(),
		&gossh.ClientConfig{HostKeyCallback: gossh.InsecureIgnoreHostKey()},
	)
	require.NoError(t, err)

	defer client.Close()

	sess, err := client.NewSession()
	require.NoError(t, err)

	_, err = sess.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, sess.Start("cv"))

	closed := make(chan struct{})

	go func() {
		defer close(closed)

		_ = client.Wait() //nolint:errcheck // The server closes the connection, which is an error.
	}()

	select {
	case <-closed:
	case <-time.After(10 * time.Second):
		t.Fatal("the connection remains open")
	}

	require.Eventually(t, func() bool {
		s.mu.Lock()
		defer s.mu.Unlock()

		return s.active == 0
	}, 10*time.Second, 5*time.Millisecond)
	cancel()
	require.NoError(t, <-done)
}
