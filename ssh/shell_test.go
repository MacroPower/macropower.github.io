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

// TestShell opens the shell of etcd over SSH, reads a file that differs from
// the one of the machine, and leaves the shell and the app.
func TestShell(t *testing.T) {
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

	require.NoError(t, sess.Shell())

	// Each step types keys, and waits for a text in the output that follows.
	for _, step := range [][2]string{
		{"", "Nix Everything"},
		{":pods\r", "CrashLoopBackOff"},
		{"js", "executable file not found"},
		{"\x1b", "jacobcolvin.com pods\a"},
		{"js", "Type help for the commands"},
		{"cat ../../../../etc/passwd\r", "Needs coffee"},
		{"\x03\x04", "jacobcolvin.com pods\a"},
		{"q", "Thanks for visiting"},
	} {
		seen := len(out.String())
		_, err := io.WriteString(in, step[0])
		require.NoError(t, err)
		require.Eventually(t, func() bool { return strings.Contains(out.String()[seen:], step[1]) },
			wait, 5*time.Millisecond, "no %q", step[1])
	}

	assert.NoError(t, sess.Wait())
}
