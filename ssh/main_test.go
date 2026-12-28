package main

import (
	"bytes"
	"context"
	"flag"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	gossh "golang.org/x/crypto/ssh"
)

const wait = 10 * time.Second

// buffer is a buffer that one goroutine writes to while another reads it.
type buffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (b *buffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.b.Write(p) //nolint:wrapcheck // A pass-through wrapper.
}

func (b *buffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.b.String()
}

// TestRun opens the real site in the real app over SSH, runs the command that
// the version string of the server names, and quits.
func TestRun(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	logs := &buffer{}
	done := make(chan error, 1)

	go func() {
		done <- run(ctx, []string{"-addr", "127.0.0.1:0", "-key", filepath.Join(t.TempDir(), "host")}, logs)
	}()

	address := regexp.MustCompile(`address=(\S+)`)
	require.Eventually(t, func() bool { return address.MatchString(logs.String()) }, wait, 5*time.Millisecond)

	client, err := gossh.Dial("tcp", address.FindStringSubmatch(logs.String())[1], &gossh.ClientConfig{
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
	require.NoError(t, sess.Shell())
	require.Eventually(
		t,
		func() bool { return strings.Contains(out.String(), "Nix Everything") },
		wait,
		5*time.Millisecond,
	)

	assert.Contains(t, out.String(), "secret-user")
	assert.Contains(t, out.String(), "mlkem768x25519-sha256")
	require.Eventually(t, func() bool { return strings.Contains(out.String(), "RTT:") }, wait, 5*time.Millisecond)

	_, hint, ok := strings.Cut(string(client.ServerVersion()), "_try_colon_")
	require.True(t, ok, "no command in %q", client.ServerVersion())

	_, err = io.WriteString(in, ":"+hint+"\r")
	require.NoError(t, err)
	// The title of the window names the open view.
	require.Eventually(
		t,
		func() bool { return strings.Contains(out.String(), "jacobcolvin.com "+hint+"\a") },
		wait,
		5*time.Millisecond,
		"no view %q", hint,
	)

	_, err = io.WriteString(in, "q")
	require.NoError(t, err)
	require.NoError(t, sess.Wait())
	assert.NotContains(t, logs.String(), "secret-user")

	cancel()

	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(wait):
		t.Fatal("run did not return")
	}
}

func TestRunErrors(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	require.NoError(t, os.WriteFile(file, []byte("not a key"), 0o600))

	tcs := map[string]struct {
		args []string
		err  string
	}{
		"argument":        {args: []string{"serve"}, err: "-h"},
		"flag":            {args: []string{"-port", "1"}, err: "-port"},
		"idle timeout":    {args: []string{"-idle-timeout", "0s"}, err: "-idle-timeout"},
		"session timeout": {args: []string{"-session-timeout", "-1s"}, err: "-session-timeout"},
		"sessions":        {args: []string{"-max-sessions", "0"}, err: "-max-sessions"},
		"rate":            {args: []string{"-rate", "-1"}, err: "-rate"},
		"site":            {args: []string{"-site", dir}, err: "set -site"},
		"key":             {args: []string{"-key", file}, err: "set -key"},
		"key variable":    {args: []string{"-key-env", "TUI_TEST_UNSET"}, err: "TUI_TEST_UNSET is not set"},
		"address":         {args: []string{"-key", filepath.Join(dir, "host"), "-addr", "nowhere"}, err: "set -addr"},
		"state address": {
			args: []string{"-key", filepath.Join(dir, "host"), "-addr", "127.0.0.1:0", "-state-addr", "nowhere"},
			err:  "set -state-addr",
		},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.ErrorContains(t, run(t.Context(), tc.args, io.Discard), tc.err)
		})
	}

	var usage strings.Builder

	require.ErrorIs(t, run(t.Context(), []string{"-h"}, &usage), flag.ErrHelp)
	assert.Contains(t, usage.String(), "-max-sessions")
}

func TestHostKeyFromEnv(t *testing.T) {
	path := filepath.Join(t.TempDir(), "host")
	want, err := hostKey(path, "")
	require.NoError(t, err)

	pem, err := os.ReadFile(path)
	require.NoError(t, err)

	tcs := map[string]struct {
		value string
		err   string
	}{
		"key":                     {value: string(pem)},
		"key without a final eol": {value: strings.TrimSpace(string(pem))},
		"empty":                   {err: "TUI_TEST_HOST_KEY is not set"},
		"not a key":               {value: "secret", err: "TUI_TEST_HOST_KEY"},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Setenv("TUI_TEST_HOST_KEY", tc.value)

			got, err := hostKey(filepath.Join(t.TempDir(), "unused"), "TUI_TEST_HOST_KEY")
			if tc.err != "" {
				require.ErrorContains(t, err, tc.err)
				assert.NotContains(t, err.Error(), "secret")

				return
			}

			require.NoError(t, err)
			assert.Equal(t, want.PublicKey().Marshal(), got.PublicKey().Marshal())
		})
	}
}
