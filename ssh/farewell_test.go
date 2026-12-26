package main

import (
	"context"
	"io"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	gossh "golang.org/x/crypto/ssh"
)

// serve runs the server on the real site until the test ends, and returns its
// address.
func serve(t *testing.T, logs *buffer) string {
	t.Helper()

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	key := filepath.Join(t.TempDir(), "host")

	go func() { done <- run(ctx, []string{"-addr", "127.0.0.1:0", "-key", key}, logs) }()

	t.Cleanup(func() {
		cancel()

		select {
		case err := <-done:
			assert.NoError(t, err)
		case <-time.After(wait):
			t.Error("run did not return")
		}
	})

	address := regexp.MustCompile(`address=(\S+)`)
	require.Eventually(t, func() bool { return address.MatchString(logs.String()) }, wait, 5*time.Millisecond)

	return address.FindStringSubmatch(logs.String())[1]
}

// TestFarewell quits the real app over SSH in each way that a visitor can.
func TestFarewell(t *testing.T) {
	t.Parallel()

	logs := &buffer{}
	addr := serve(t, logs)

	tcs := map[string]struct {
		read bool   // whether to read a post first
		quit string // the keys that quit
		want string // the facts of the visit
	}{
		"q":              {quit: "q", want: `\d+s`},
		"ctrl-c":         {quit: "\x03", want: `\d+s`},
		"command":        {quit: ":q\r", want: `\d+s`},
		"q after a post": {read: true, quit: "q", want: `\d+s, 1 post read`},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			client, err := gossh.Dial("tcp", addr, &gossh.ClientConfig{
				User:            "secret-user",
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
			shows := func(want string) {
				t.Helper()
				require.Eventually(t, func() bool { return strings.Contains(out.String(), want) },
					wait, 5*time.Millisecond, "no %q", want)
			}

			require.NoError(t, sess.Shell())
			shows("Nix Everything")

			if tc.read {
				_, err = io.WriteString(in, "1\r")
				require.NoError(t, err)
				shows("min left")
			}

			_, err = io.WriteString(in, tc.quit)
			require.NoError(t, err)
			require.NoError(t, sess.Wait())
			assert.Regexp(t, `Thanks for visiting, secret-user\. `+tc.want+
				`\. Come back any time: ssh tui\.jacobcolvin\.com`, out.String())
			assert.NotContains(t, logs.String(), "secret-user")
		})
	}
}
