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

// TestPods deletes the pod of coredns over SSH, which breaks the host name in
// the title of the window until another pod runs. Then it upgrades the
// coffee-operator, which gives the pod of jacob the coffee that it waits for.
func TestPods(t *testing.T) {
	t.Parallel()

	client, err := gossh.Dial("tcp", serve(t, &buffer{}), &gossh.ClientConfig{
		User:            "visitor",
		HostKeyCallback: gossh.InsecureIgnoreHostKey(),
	})
	require.NoError(t, err)

	defer client.Close()

	sess, err := client.NewSession()
	require.NoError(t, err)
	require.NoError(t, sess.RequestPty("xterm-256color", 36, 120, nil))

	in, err := sess.StdinPipe()
	require.NoError(t, err)

	out := &buffer{}
	sess.Stdout = out
	seen := 0
	// Then types keys, and waits for a text in the output that follows.
	then := func(keys, want string) {
		t.Helper()

		seen = len(out.String())
		_, err := io.WriteString(in, keys)
		require.NoError(t, err)
		require.Eventually(t, func() bool { return strings.Contains(out.String()[seen:], want) },
			wait, 5*time.Millisecond, "no %q", want)
	}

	require.NoError(t, sess.Shell())
	then("", "Nix Everything")
	then(":pods\r", "CrashLoopBackOff")
	then("j\x0b", "Delete pod/coredns")
	then("\r", "SERVFAIL pods\a")
	then("", "jacobcolvin.com pods\a")
	then(":helm upgrade coffee-operator --set beans=1\r", "Happy Helming")
	// The scheduler has the last row, and its logs name the pod of jacob.
	then("G\r", "Waiting for coffee")
	require.Eventually(t, func() bool {
		_, err := io.WriteString(in, "h\r") // opens the logs again

		return assert.NoError(t, err) && strings.Contains(out.String()[seen:], "Successfully bound")
	}, wait, 250*time.Millisecond)
	then("q", "Thanks for visiting")
	assert.NoError(t, sess.Wait())
}
