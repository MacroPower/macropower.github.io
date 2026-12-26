package main

import (
	"bytes"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	gossh "golang.org/x/crypto/ssh"
)

// TestCommands runs commands on the real site over one connection.
func TestCommands(t *testing.T) {
	t.Parallel()

	client, err := gossh.Dial("tcp", serve(t, &buffer{}), &gossh.ClientConfig{
		HostKeyCallback: gossh.InsecureIgnoreHostKey(),
	})
	require.NoError(t, err)

	defer client.Close()

	run := func(line string) []byte {
		sess, err := client.NewSession()
		require.NoError(t, err)

		out, err := sess.Output(line)
		require.NoError(t, err)

		return out
	}

	want, err := os.ReadFile("../static/files/ColvinJacobCV.pdf")
	require.NoError(t, err)
	assert.True(t, bytes.Equal(want, run("cv.pdf")), "the PDF arrives without changes")
	assert.Regexp(t, `^AGE +TYPE +REASON +OBJECT +MESSAGE\n`, string(run("events")))
}
