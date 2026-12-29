package main

import (
	"io"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	gossh "golang.org/x/crypto/ssh"
)

// TestEncoreQuit presses Ctrl+C while the real app plays the clip. Bubble Tea
// holds each frame for a few milliseconds before it writes it, and only a quit in
// that time can put the frame on the normal screen. So each play presses the key
// at another time around the second frame, which is due after 83 ms.
func TestEncoreQuit(t *testing.T) {
	t.Parallel()

	addr := serve(t, &buffer{})

	client, err := gossh.Dial("tcp", addr, &gossh.ClientConfig{
		User:            "jane",
		HostKeyCallback: gossh.InsecureIgnoreHostKey(),
	})
	require.NoError(t, err)

	defer client.Close()

	for i := range 5 {
		sess, err := client.NewSession()
		require.NoError(t, err)
		require.NoError(t, sess.RequestPty("xterm-256color", 36, 120, nil))

		in, err := sess.StdinPipe()
		require.NoError(t, err)

		out := &buffer{}
		sess.Stdout = out

		require.NoError(t, sess.Shell())
		require.Eventually(t, func() bool { return strings.Contains(out.String(), "Nix Everything") },
			wait, 5*time.Millisecond)

		_, err = io.WriteString(in, ":rr\r")
		require.NoError(t, err)
		require.Eventually(t, func() bool { return strings.Count(out.String(), "▀") > 1000 }, wait, time.Millisecond)

		time.Sleep(time.Duration(70+5*i) * time.Millisecond)

		_, err = io.WriteString(in, "\x03")
		require.NoError(t, err)
		require.NoError(t, sess.Wait())

		_, after, ok := strings.CutLast(out.String(), "\x1b[?1049l")
		require.True(t, ok, "it leaves the alternate screen")
		assert.NotContains(t, after, "▀", "no frame lands on the normal screen in play %d", i)
		assert.Contains(t, after, "Thanks for visiting, jane.")
	}
}
