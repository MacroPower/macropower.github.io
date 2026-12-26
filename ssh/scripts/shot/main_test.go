package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// needTmux skips a test that drives the app on a computer without the programs
// for it.
func needTmux(t *testing.T) {
	t.Helper()

	for _, name := range []string{"tmux", "ssh"} {
		_, err := exec.LookPath(name)
		if err != nil {
			t.Skipf("no %s on PATH", name)
		}
	}
}

// assertClean checks that no file and no process of this test process remains.
func assertClean(t *testing.T) {
	t.Helper()

	prefix := fmt.Sprintf("/tmp/shot-%d-", os.Getpid())
	dirs, err := filepath.Glob(prefix + "*")
	require.NoError(t, err)
	assert.Empty(t, dirs)

	// The server of tmux can end a moment after the command that stops it.
	require.Eventually(t, func() bool {
		out, err := exec.CommandContext(t.Context(), "ps", "ax", "-ww", "-o", "args").Output()

		return assert.NoError(t, err) && !strings.Contains(string(out), prefix)
	}, 10*time.Second, 50*time.Millisecond, "a server or a tmux still runs")
}

func TestRun(t *testing.T) {
	needTmux(t)
	t.Chdir("../..") // The command builds the server of this directory.

	var out, logs strings.Builder

	// The messages of the app disappear after a few seconds, so F12 comes before
	// the step that shows one.
	err := run(t.Context(), []string{"-size", "80x24,160x45", "F12", ":pods;", "BSpace", "Enter", "q"}, &out, &logs)
	require.NoError(t, err, logs.String())
	assert.Empty(t, logs.String())
	assertClean(t)

	// The first part is the empty text before the first title.
	shots := regexp.MustCompile(`(?m)^== `).Split(out.String(), -1)[1:]
	tcs := []struct {
		title string
		want  string
	}{
		{title: "start", want: "Nix Everything"},
		{title: "F12 (no change)", want: "Nix Everything"},
		{title: ":pods;", want: "> pods;"},
		{title: "BSpace", want: "> pods "},
		{title: "Enter", want: "CrashLoopBackOff"},
		{title: "q (the session ended)", want: "Thanks for visiting, visitor."},
	}
	require.Len(t, shots, 2*len(tcs))

	for i, shot := range shots {
		tc, size, width := tcs[i%len(tcs)], "80x24", 80
		if i >= len(tcs) {
			size, width = "160x45", 160
		}

		title, screen, _ := strings.Cut(shot, "\n")
		assert.Equal(t, size+": "+tc.title, title)
		assert.Contains(t, screen, tc.want, title)
		assert.NotContains(t, screen, "\x1b", title)

		if !strings.HasPrefix(tc.title, "q") {
			assert.Contains(t, screen, "┐\n", title)
			assert.Len(t, []rune(regexp.MustCompile(`(?m)^┌.*┐$`).FindString(screen)), width, title)
		}
	}
}

func TestRunSettle(t *testing.T) {
	needTmux(t)
	t.Chdir("../..") // The command builds the server of this directory.

	var out, logs strings.Builder

	// The pod of the upgrade changes every 1.5 seconds until it runs. The rest
	// of the settle time is for a slow machine.
	err := run(t.Context(), []string{
		"-size", "80x24", "-settle", "4s", ":helm upgrade coffee-operator --set beans=1", "Enter",
	}, &out, &logs)
	require.NoError(t, err, logs.String())
	assertClean(t)

	_, last, ok := strings.Cut(out.String(), "== 80x24: Enter\n")
	require.True(t, ok, out.String())
	assert.Regexp(t, `coffee-operator-\S+ +1/1 +Running`, last)
	assert.NotContains(t, last, "Terminating")
}

func TestRunColor(t *testing.T) {
	needTmux(t)
	t.Chdir("../..") // The command builds the server of this directory.

	var out, logs strings.Builder

	err := run(t.Context(), []string{"-size", "80x24", "-color", "q", "x"}, &out, &logs)
	require.ErrorIs(t, err, errEnded)
	require.ErrorContains(t, err, `before the step "x"`)
	assert.Contains(t, out.String(), "\x1b[")
	assertClean(t)
}

// canceler cancels a context at the first write, which is the first screen.
type canceler context.CancelFunc

func (c canceler) Write(p []byte) (int, error) {
	c()

	return len(p), nil
}

func TestRunCanceled(t *testing.T) {
	needTmux(t)
	t.Chdir("../..") // The command builds the server of this directory.

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	require.ErrorIs(t, run(ctx, []string{"j", "j"}, canceler(cancel), io.Discard), context.Canceled)
	assertClean(t)
}

// module returns the directory of a module that holds only main, to build in
// place of the server.
func module(t *testing.T, main string) string {
	t.Helper()

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module server\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\n"+main), 0o600))

	return dir
}

func TestRunCanceledBuild(t *testing.T) {
	needTmux(t)
	t.Chdir(module(t, "func main() {}\n"))

	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	t.Setenv("GOTMPDIR", "")

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	// The work directory of Go exists only during the build.
	go func() {
		for ctx.Err() == nil {
			for _, dir := range []string{tmp, fmt.Sprintf("/tmp/shot-%d-*", os.Getpid())} {
				//nolint:errcheck // The pattern is valid.
				if work, _ := filepath.Glob(filepath.Join(dir, "go-build*")); len(work) > 0 {
					cancel()
				}
			}

			time.Sleep(time.Millisecond)
		}
	}()

	require.ErrorContains(t, run(ctx, nil, io.Discard, io.Discard), "build the server")
	require.ErrorIs(t, ctx.Err(), context.Canceled)

	left, err := os.ReadDir(tmp)
	require.NoError(t, err)
	assert.Empty(t, left)
	assertClean(t)
}

func TestRunBrokenServer(t *testing.T) {
	needTmux(t)

	tcs := map[string]struct {
		main string
		err  string
		logs string
	}{
		"does not compile": {
			main: "func main() { missing() }\n",
			err:  "build the server",
			logs: "undefined: missing",
		},
		"exits before it listens": {
			main: "import \"os\"\n\nfunc main() {\n\tos.Stderr.WriteString(\"no site in ..\\n\")\n\tos.Exit(1)\n}\n",
			err:  errStart.Error(),
			logs: "no site in ..",
		},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Chdir(module(t, tc.main))

			var out, logs strings.Builder

			require.ErrorContains(t, run(t.Context(), nil, &out, &logs), tc.err)
			assert.Contains(t, logs.String(), tc.logs)
			assert.Empty(t, out.String())
			assertClean(t)
		})
	}
}

func TestRunRepeatedSize(t *testing.T) {
	needTmux(t)
	t.Chdir("../..") // The command builds the server of this directory.

	var out, logs strings.Builder

	require.NoError(t, run(t.Context(), []string{"-size", "80x24,80x24,80x24"}, &out, &logs), logs.String())
	assert.Equal(t, 3, strings.Count(out.String(), "== 80x24: start\n"))
	assertClean(t)
}

func TestRunErrors(t *testing.T) {
	t.Parallel()

	for _, size := range []string{"", "80", "80x", "80x24,", "0x24", "80x-1", "80x24x2"} {
		t.Run(size, func(t *testing.T) {
			t.Parallel()

			assert.ErrorContains(t, run(t.Context(), []string{"-size", size}, io.Discard, io.Discard), "-size")
		})
	}

	var usage strings.Builder

	require.ErrorIs(t, run(t.Context(), []string{"-h"}, io.Discard, &usage), flag.ErrHelp)
	assert.Contains(t, usage.String(), "tmux send-keys")
	assert.Contains(t, usage.String(), "-settle")
}

func TestWatch(t *testing.T) {
	t.Parallel()

	panicked := `time=1 level=ERROR msg="session panicked" stack=` + strings.Repeat("x", 1<<20) + "\n"
	log := `time=1 level=INFO msg="server started" address=127.0.0.1:4321 posts=7` + "\n" +
		`time=1 level=INFO msg="session started"` + "\n" + panicked + "ssh: no newline"

	var out strings.Builder

	started := make(chan string, 1)
	watch(strings.NewReader(log), started, &out)
	assert.Equal(t, "127.0.0.1:4321", <-started)
	assert.Equal(t, panicked+"ssh: no newline", out.String())
}
