package main

import (
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	gossh "golang.org/x/crypto/ssh"
)

// TestCameo logs in to the real app with the hidden login name.
func TestCameo(t *testing.T) {
	t.Parallel()

	logs := &buffer{}
	addr := serve(t, logs)

	connect := func(t *testing.T) (*gossh.Session, *buffer) {
		t.Helper()

		client, err := gossh.Dial("tcp", addr, &gossh.ClientConfig{
			User:            "rick",
			HostKeyCallback: gossh.InsecureIgnoreHostKey(),
		})
		require.NoError(t, err)
		t.Cleanup(func() { _ = client.Close() })

		sess, err := client.NewSession()
		require.NoError(t, err)

		out := &buffer{}
		sess.Stdout, sess.Stderr = out, out

		return sess, out
	}

	t.Run("clip", func(t *testing.T) {
		t.Parallel()

		sess, out := connect(t)
		require.NoError(t, sess.RequestPty("xterm-256color", 36, 120, nil))

		in, err := sess.StdinPipe()
		require.NoError(t, err)
		require.NoError(t, sess.Shell())
		require.Eventually(t, func() bool { return strings.Count(out.String(), "▀") > 1000 }, wait, 5*time.Millisecond)

		_, err = io.WriteString(in, "x")
		require.NoError(t, err)
		require.NoError(t, sess.Wait())

		_, after, ok := strings.CutLast(out.String(), "\x1b[?1049l")
		require.True(t, ok, "it leaves the alternate screen")
		assert.NotContains(t, after, "▀", "no frame lands on the normal screen")
		assert.Contains(t, after, "Thanks for visiting, rick.")
		assert.NotContains(t, out.String(), "Nix Everything")
		assert.NotContains(t, logs.String(), "rick")
	})

	t.Run("small window", func(t *testing.T) {
		t.Parallel()

		sess, out := connect(t)
		require.NoError(t, sess.RequestPty("xterm-256color", 20, 60, nil))

		// Without a pipe, the client closes the input at once, which ends the
		// session.
		_, err := sess.StdinPipe()
		require.NoError(t, err)
		require.NoError(t, sess.Shell())

		exit, ok := errors.AsType[*gossh.ExitError](sess.Wait())
		require.True(t, ok)
		assert.Equal(t, 1, exit.ExitStatus())
		assert.Contains(t, out.String(), "That needs a window of 64 by 24.")
		assert.NotContains(t, out.String(), "Thanks for visiting")
		assert.NotContains(t, out.String(), "This site needs a window")
	})

	t.Run("command", func(t *testing.T) {
		t.Parallel()

		sess, out := connect(t)
		require.NoError(t, sess.Run("posts"))
		assert.Contains(t, out.String(), "Nix Everything")
	})
}
