package main

import (
	"context"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	gossh "golang.org/x/crypto/ssh"

	"github.com/MacroPower/macropower.github.io/ssh/content"
	"github.com/MacroPower/macropower.github.io/ssh/server"
	"github.com/MacroPower/macropower.github.io/ssh/ui"
)

// TestPlay runs the load on the real site in the largest and in the smallest
// window. The load fails when its keys do not show the text that they must show.
func TestPlay(t *testing.T) {
	t.Parallel()

	tcs := map[string]struct {
		terminal      string
		width, height int
		pictures      bool
	}{
		"kitty":        {terminal: "kitty", width: maxWidth, height: maxHeight, pictures: true},
		"xterm":        {terminal: "xterm", width: maxWidth, height: maxHeight},
		"small window": {terminal: "kitty", width: minWidth, height: minHeight, pictures: true},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			key, secret, err := newHostKey()
			require.NoError(t, err)

			u := &users{
				addr: serve(t, secret), key: key, terminal: tc.terminal,
				count: 2, width: tc.width, height: tc.height, gap: time.Millisecond,
			}
			defer u.close()

			want := []string{"start"}
			for _, s := range steps {
				want = append(want, s.name)
			}

			var got []string

			require.NoError(t, u.play(t.Context(), func(step string, err error) error {
				got = append(got, step)

				return err
			}))
			assert.Equal(t, want, got)
			assert.Equal(t, tc.pictures, u.pictures() > 0, "%d pictures", u.pictures())
		})
	}
}

// serve runs the server on the real site until the test ends, and returns its
// address.
func serve(t *testing.T, secret string) string {
	t.Helper()

	site, err := content.Load(os.DirFS("../../.."))
	require.NoError(t, err)

	key, err := gossh.ParsePrivateKey([]byte(secret))
	require.NoError(t, err)

	ln, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	srv := server.New(key, ui.New(site).Model,
		server.WithRateLimit(0), server.WithLogger(slog.New(slog.DiscardHandler)))

	go func() { done <- srv.Serve(ctx, ln) }()

	t.Cleanup(func() {
		cancel()
		assert.NoError(t, <-done)
	})

	return ln.Addr().String()
}

// TestPlayStops checks that the load reports a server that is gone.
func TestPlayStops(t *testing.T) {
	t.Parallel()

	key, secret, err := newHostKey()
	require.NoError(t, err)

	u := &users{
		addr: serve(t, secret), key: key, terminal: "xterm",
		count: 1, width: 120, height: 36, gap: time.Millisecond,
	}

	var got []string

	err = u.play(t.Context(), func(step string, err error) error {
		got = append(got, step)

		u.close()

		return err
	})
	require.ErrorIs(t, err, errGone)
	assert.Equal(t, []string{"start", steps[0].name}, got)
}

// TestOpenStops checks that the load stops when the server accepts a connection
// and never answers.
func TestOpenStops(t *testing.T) {
	t.Parallel()

	key, _, err := newHostKey()
	require.NoError(t, err)

	ln, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)

	defer ln.Close() //nolint:errcheck // The test is over.

	u := &users{addr: ln.Addr().String(), key: key, terminal: "xterm", count: 1, width: 120, height: 36}

	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()

	done := make(chan error, 1)

	go func() { done <- u.open(ctx) }()

	select {
	case err := <-done:
		require.ErrorIs(t, err, context.DeadlineExceeded)
	case <-time.After(10 * time.Second):
		t.Fatal("open does not stop")
	}
}

// fakeDocker puts a docker in the PATH that runs the body of a shell script. It
// returns a function that lists the arguments of each call.
func fakeDocker(t *testing.T, body string) func() []string {
	t.Helper()

	dir := t.TempDir()
	log := filepath.Join(dir, "log")

	//nolint:gosec // The test runs the file.
	require.NoError(t, os.WriteFile(filepath.Join(dir, "docker"), []byte(`#!/bin/sh
echo "$@" >> "`+log+`"
`+body+"\n"), 0o700))
	t.Setenv("PATH", dir)

	return func() []string {
		b, err := os.ReadFile(log)
		require.NoError(t, err)

		return strings.Split(strings.TrimSpace(string(b)), "\n")
	}
}

// TestStart checks that the container gets the limits.
//
//nolint:paralleltest // It changes PATH.
func TestStart(t *testing.T) {
	calls := fakeDocker(t, `if [ "$1" = inspect ]; then echo 65532:65532; fi`)

	c, err := startContainer(t.Context(), "tui-load", "secret", 7)
	require.NoError(t, err)
	assert.Equal(t, "65532:65532", c.user)

	got := calls()
	require.Len(t, got, 2)
	assert.Equal(t, "run --detach --name "+c.name+
		" --memory 256m --memory-swap 256m --cpus 1"+
		" --env SSH_HOST_KEY --env GOMEMLIMIT=180MiB"+
		" --publish "+c.addr+":2222 tui-load -max-sessions 7", got[0])
	assert.Equal(t, "inspect --format {{.Config.User}} "+c.name, got[1])
}

// TestStartFails checks that the load removes a container that Docker creates but
// does not start.
//
//nolint:paralleltest // It changes PATH.
func TestStartFails(t *testing.T) {
	calls := fakeDocker(t, `if [ "$1" = run ]; then echo "no such command" >&2; exit 127; fi`)

	_, err := startContainer(t.Context(), "tui-load", "secret", 1)
	require.ErrorContains(t, err, "no such command")

	got := calls()
	require.Len(t, got, 2)

	name := regexp.MustCompile(`--name (\S+)`).FindStringSubmatch(got[0])
	require.NotNil(t, name, got[0])
	assert.Equal(t, "rm --force "+name[1], got[1])
}

// TestStats checks that the load reads the cgroup of the server as its user.
//
//nolint:paralleltest // It changes PATH.
func TestStats(t *testing.T) {
	calls := fakeDocker(t, `printf '228589568\nlow 0\noom 1\noom_kill 3\n'`)
	c := &container{name: "tui-load-x", user: "65532"}

	got, err := c.stats(t.Context())
	require.NoError(t, err)
	assert.Equal(t, stats{peak: 228589568, kills: 3}, got)
	assert.Equal(t, []string{
		"run --rm --network none --pid container:tui-load-x --user 65532 " + readerImage +
			" cat /proc/1/root/sys/fs/cgroup/memory.peak /proc/1/root/sys/fs/cgroup/memory.events",
	}, calls())
}

//nolint:paralleltest // It changes PATH.
func TestKilled(t *testing.T) {
	tcs := map[string]struct {
		docker string
		want   bool
	}{
		"killed":     {docker: `[ "$1" = wait ] || echo true`, want: true},
		"ended":      {docker: `[ "$1" = wait ] || echo false`},
		"wait fails": {docker: `[ "$1" != wait ] || exit 1; echo true`},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			calls := fakeDocker(t, tc.docker)

			assert.Equal(t, tc.want, (&container{name: "tui-load-x"}).killed(t.Context()))
			assert.Equal(t, "wait tui-load-x", calls()[0])
		})
	}
}

//nolint:paralleltest // It changes PATH.
func TestReport(t *testing.T) {
	tcs := map[string]struct {
		docker string
		err    error // the error of the step
		row    string
		want   []string // parts of the returned error
	}{
		"numbers": {
			docker: `printf '228589568\noom_kill 2\n'`,
			row:    "scroll         218 MiB        2        6\n",
		},
		"killed in the step": {
			docker: `[ "$1" != inspect ] || echo true`,
			err:    errGone,
			row:    "scroll               -        1        6\n",
			want:   []string{"ran out of memory in the step scroll"},
		},
		"killed before the numbers": {
			docker: `[ "$1" != run ] || exit 1; [ "$1" != inspect ] || echo true`,
			row:    "scroll               -        1        6\n",
			want:   []string{"ran out of memory in the step scroll"},
		},
		"not killed": {
			docker: `case "$1" in inspect) echo false ;; logs) echo "bad key" >&2 ;; esac`,
			err:    errGone,
			want:   []string{"step scroll", errGone.Error(), "bad key"},
		},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			fakeDocker(t, tc.docker)

			var w strings.Builder

			err := (&container{name: "tui-load-x"}).report(t.Context(), &w, "scroll", 6, tc.err)
			assert.Equal(t, tc.row, w.String())

			if tc.want == nil {
				require.NoError(t, err)
			}

			for _, want := range tc.want {
				require.ErrorContains(t, err, want)
			}
		})
	}
}

func TestParseStats(t *testing.T) {
	t.Parallel()

	const events = "low 0\nhigh 0\nmax 12\noom 1\noom_kill 3\noom_group_kill 0"

	tcs := map[string]struct {
		text string
		want stats
		err  string
	}{
		"both files": {text: "228589568\n" + events, want: stats{peak: 228589568, kills: 3}},
		"no peak":    {text: events, err: "memory.peak"},
		"no events":  {text: "228589568", err: "oom_kill"},
		"no number":  {text: "1\noom_kill x", err: "memory.events"},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := parseStats(tc.text)
			if tc.err != "" {
				require.ErrorContains(t, err, tc.err)

				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

// TestProductionLimits compares the limits with those of the Worker, because
// the peak depends on them.
func TestProductionLimits(t *testing.T) {
	t.Parallel()

	b, err := os.ReadFile("../../worker/src/container.ts")
	require.NoError(t, err)

	for want, pattern := range map[string]string{
		memory:     `memoryMib: (\d+)`,
		cpus:       `vcpu: (\d+)`,
		goMemLimit: `GOMEMLIMIT: "(\w+)"`,
	} {
		found := regexp.MustCompile(pattern).FindSubmatch(b)
		require.NotNil(t, found, pattern)

		got := string(found[1])
		if want == memory {
			got += "m"
		}

		assert.Equal(t, want, got, pattern)
	}
}

func TestRunErrors(t *testing.T) {
	t.Parallel()

	tcs := map[string]struct {
		args []string
		err  string
	}{
		"argument": {args: []string{"tui"}, err: "tui"},
		"sessions": {args: []string{"-sessions", "0"}, err: "-sessions"},
		"narrow":   {args: []string{"-width", "59"}, err: "-width must be from 60 to 300"},
		"wide":     {args: []string{"-width", "301"}, err: "-width must be from 60 to 300"},
		"low":      {args: []string{"-height", "19"}, err: "-height must be from 20 to 100"},
		"high":     {args: []string{"-height", "101"}, err: "-height must be from 20 to 100"},
		"terminal": {args: []string{"-terminal", "foot"}, err: "foot"},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.ErrorContains(t, run(t.Context(), tc.args, io.Discard), tc.err)
		})
	}
}
