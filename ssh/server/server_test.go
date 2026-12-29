package server_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	tea "charm.land/bubbletea/v2"
	gossh "golang.org/x/crypto/ssh"

	"github.com/MacroPower/macropower.github.io/ssh/server"
	"github.com/MacroPower/macropower.github.io/ssh/visitor"
)

const (
	// Wait is how long a test waits for something that must happen.
	wait = 10 * time.Second

	leaveAltScreen = "\x1b[?1049l"
)

// app is a small full-screen app. It shows the last key, quits on q, and
// panics on p.
type app struct{ key string }

func (a app) Init() tea.Cmd { return nil }

func (a app) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if msg, ok := msg.(tea.KeyPressMsg); ok {
		a.key = msg.String()
		switch a.key {
		case "q":
			return a, tea.Quit
		case "p":
			panic("broken app")
		}
	}

	return a, nil
}

func (a app) View() tea.View {
	v := tea.NewView("key=" + a.key + ".\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("#61afef")).Render("blue"))
	v.AltScreen = true
	v.ReportFocus = true

	return v
}

func newApp(visitor.Facts) tea.Model { return app{} }

// buffer lets a test read what a session is writing.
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

// running is a server that listens on a port of its own.
type running struct {
	addr string
	logs *buffer
	stop func() // stops the server and waits for Serve to return
}

func start(t *testing.T, newModel func(visitor.Facts) tea.Model, opts ...server.Option) running {
	t.Helper()

	key, err := server.HostKey(filepath.Join(t.TempDir(), "host"))
	require.NoError(t, err)

	ln, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)

	logs := &buffer{}
	opts = append([]server.Option{server.WithLogger(slog.New(slog.NewTextHandler(logs, nil)))}, opts...)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)

	go func() { done <- server.New(key, newModel, opts...).Serve(ctx, ln) }()

	stop := sync.OnceFunc(func() {
		cancel()

		select {
		case err := <-done:
			require.NoError(t, err)
		case <-time.After(wait):
			t.Error("the server did not stop")
		}
	})
	t.Cleanup(stop)

	return running{addr: ln.Addr().String(), logs: logs, stop: stop}
}

func dial(t *testing.T, addr string) *gossh.Client {
	t.Helper()

	client, err := gossh.Dial("tcp", addr, &gossh.ClientConfig{
		User:            "secret-user",
		HostKeyCallback: gossh.InsecureIgnoreHostKey(),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.Close() })

	return client
}

// session is an interactive session that ran the default shell.
type session struct {
	*gossh.Session
	in  io.WriteCloser
	out *buffer
}

// open starts a session. Each env has the form NAME=value.
func open(t *testing.T, client *gossh.Client, env ...string) session {
	t.Helper()

	sess, err := client.NewSession()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sess.Close() })
	require.NoError(t, sess.RequestPty("xterm-256color", 24, 80, nil))

	for _, e := range env {
		name, value, _ := strings.Cut(e, "=")
		require.NoError(t, sess.Setenv(name, value))
	}

	in, err := sess.StdinPipe()
	require.NoError(t, err)

	out := &buffer{}
	sess.Stdout, sess.Stderr = out, out
	require.NoError(t, sess.Shell())

	return session{Session: sess, in: in, out: out}
}

func (s session) press(t *testing.T, keys string) {
	t.Helper()

	_, err := io.WriteString(s.in, keys)
	require.NoError(t, err)
}

func (s session) shows(t *testing.T, want string) {
	t.Helper()

	require.Eventually(t, func() bool { return strings.Contains(s.out.String(), want) }, wait, 5*time.Millisecond,
		"no %q in %q", want, s.out)
}

// exit waits for the end of the session and returns its exit status.
func (s session) exit(t *testing.T) int {
	t.Helper()

	done := make(chan error, 1)
	go func() { done <- s.Wait() }()

	select {
	case err := <-done:
		if exit, ok := errors.AsType[*gossh.ExitError](err); ok {
			return exit.ExitStatus()
		}

		require.NoError(t, err)

		return 0

	case <-time.After(wait):
		t.Fatalf("the session did not end after %q", s.out)

		return 0
	}
}

func TestSession(t *testing.T) {
	t.Parallel()

	srv := start(t, newApp)
	s := open(t, dial(t, srv.addr))
	s.shows(t, "key=.")
	s.press(t, "Z")
	s.shows(t, "Z")
	s.press(t, "q")
	assert.Equal(t, 0, s.exit(t))

	_, after, ok := strings.Cut(s.out.String(), leaveAltScreen)
	require.True(t, ok, "the terminal is not restored: %q", s.out)
	assert.Regexp(
		t,
		`Thanks for visiting, secret-user\. \d+s\. Come back any time: ssh tui\.jacobcolvin\.com\r?\n$`,
		after,
	)

	srv.stop()

	logs := srv.logs.String()
	assert.Contains(t, logs, "session started")
	assert.Contains(t, logs, "reason=quit")
	assert.NotContains(t, logs, "secret-user")
	assert.NotContains(t, logs, "127.0.0.1")
}

func TestVersion(t *testing.T) {
	t.Parallel()

	srv := start(t, newApp)
	version := string(dial(t, srv.addr).ServerVersion())

	// RFC 4253, section 4.2, allows printable ASCII without spaces or minus
	// signs after the prefix, and 255 characters with the final CR and LF.
	assert.Regexp(t, `^SSH-2\.0-[!-,.-~]+$`, version)
	assert.LessOrEqual(t, len(version)+len("\r\n"), 255)
	assert.Contains(t, version, "jacobcolvin.com")
}

func TestTrueColor(t *testing.T) {
	t.Parallel()

	const (
		query     = "\x1bP+q524742\x1b\\" // XTGETTCAP for RGB
		reply     = "\x1bP1+r524742\x1b\\"
		trueColor = "38;2;97;175;239"
	)

	srv := start(t, newApp)
	s := open(t, dial(t, srv.addr))
	s.shows(t, "blue")
	s.shows(t, query)
	assert.NotContains(t, s.out.String(), trueColor)
	s.press(t, reply)
	s.shows(t, trueColor)
}

func TestWindowSize(t *testing.T) {
	t.Parallel()

	sizes := make(chan tea.WindowSizeMsg, 16)
	srv := start(t, func(visitor.Facts) tea.Model { return sizeRecorder{sizes} })
	client := dial(t, srv.addr)
	sess, err := client.NewSession()
	require.NoError(t, err)

	in, err := sess.StdinPipe() // without it, the client closes the input
	require.NoError(t, err)
	require.NoError(t, sess.RequestPty("xterm", 1_000_000, 2_000_000, nil))
	require.NoError(t, sess.Shell())

	next := func() tea.WindowSizeMsg {
		select {
		case size := <-sizes:
			return size
		case <-time.After(wait):
			t.Fatal("the app received no window size")

			return tea.WindowSizeMsg{}
		}
	}
	// The server caps the size that a client claims.
	limit := tea.WindowSizeMsg{Width: 300, Height: 100}
	assert.Equal(t, limit, next())

	// A report in the input does not avoid the limit.
	_, err = io.WriteString(in, "\x1b[8;5000;5000t")
	require.NoError(t, err)

	// The app gets the last of many sizes, and few of the others.
	const changes = 200

	for i := range changes {
		require.NoError(t, sess.WindowChange(30, 90+changes-1-i))
	}

	n := 0
	for size := next(); size != (tea.WindowSizeMsg{Width: 90, Height: 30}); size = next() {
		assert.LessOrEqual(t, size.Width, limit.Width)

		n++
	}

	assert.Less(t, n, changes/4)
}

// sizeRecorder sends each window size to a channel.
type sizeRecorder struct{ sizes chan<- tea.WindowSizeMsg }

func (r sizeRecorder) Init() tea.Cmd { return nil }

func (r sizeRecorder) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		r.sizes <- size
	}

	return r, nil
}

func (r sizeRecorder) View() tea.View { return tea.NewView("") }

func TestRefusedSession(t *testing.T) {
	t.Parallel()

	srv := start(t, newApp)
	tcs := map[string]struct {
		pty bool
		run func(*gossh.Session) error
		err string
	}{
		"command": {
			run: func(s *gossh.Session) error { return s.Start("cat /etc/passwd") },
			err: "does not run commands",
		},
		"command with a terminal": {
			pty: true,
			run: func(s *gossh.Session) error { return s.Start("sh") },
			err: "does not run commands",
		},
		"no terminal": {
			run: func(s *gossh.Session) error { return s.Shell() },
			err: "needs a terminal",
		},
	}

	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			sess, err := dial(t, srv.addr).NewSession()
			require.NoError(t, err)

			var stdout, stderr buffer

			sess.Stdout, sess.Stderr = &stdout, &stderr
			if tc.pty {
				require.NoError(t, sess.RequestPty("xterm", 24, 80, nil))
			}

			require.NoError(t, tc.run(sess))

			var exit *gossh.ExitError

			require.ErrorAs(t, sess.Wait(), &exit)
			assert.Equal(t, 1, exit.ExitStatus())
			assert.Contains(t, stderr.String(), tc.err)
			assert.Equal(t, 1, strings.Count(stderr.String(), "\n"))
			assert.Empty(t, stdout.String())
		})
	}
}

// echo is a [server.CommandFunc] that prints what it gets. The command "fail"
// fails.
func echo(line string, width int, colors colorprofile.Profile) ([]byte, bool) {
	return fmt.Appendf(nil, "%s width=%d colors=%s\n", line, width, colors), line != "fail"
}

func TestCommand(t *testing.T) {
	t.Parallel()

	srv := start(t, newApp, server.WithCommands(echo))
	tcs := map[string]struct {
		term           string // empty for no terminal
		width          int
		line           string
		stdout, stderr string
		status         int
	}{
		"command":        {line: "secret -o yaml", stdout: "secret -o yaml width=0 colors=NoTTY\n"},
		"failed command": {line: "fail", stderr: "fail width=0 colors=NoTTY\n", status: 1},
		"terminal": {
			term: "xterm-256color", width: 100, line: "secret", stdout: "secret width=100 colors=ANSI256\r\n",
		},
		"huge terminal": {
			term:   "xterm",
			width:  100_000,
			line:   "secret",
			stdout: "secret width=300 colors=ANSI\r\n",
		},
		"terminal without a size": {term: "xterm", line: "secret", stdout: "secret width=80 colors=ANSI\r\n"},
		"terminal that has no color": {
			term:   "dumb",
			width:  90,
			line:   "secret",
			stdout: "secret width=90 colors=NoTTY\r\n",
		},
	}

	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			sess, err := dial(t, srv.addr).NewSession()
			require.NoError(t, err)

			var stdout, stderr buffer

			sess.Stdout, sess.Stderr = &stdout, &stderr
			if tc.term != "" {
				require.NoError(t, sess.RequestPty(tc.term, 24, tc.width, nil))
			}

			err = sess.Run(tc.line)
			if exit, ok := errors.AsType[*gossh.ExitError](err); ok {
				assert.Equal(t, tc.status, exit.ExitStatus())
			} else {
				require.NoError(t, err)
				assert.Equal(t, 0, tc.status)
			}

			assert.Equal(t, tc.stdout, stdout.String())
			assert.Equal(t, tc.stderr, stderr.String())
			assert.NotContains(t, srv.logs.String(), "secret")
		})
	}
}

// refusal runs a command and returns why the server refused it, or "".
func refusal(t *testing.T, client *gossh.Client) string {
	t.Helper()

	sess, err := client.NewSession()
	require.NoError(t, err)

	defer sess.Close()

	var stderr buffer

	sess.Stderr = &stderr

	err = sess.Run("cv")
	if err != nil {
		_, ok := errors.AsType[*gossh.ExitError](err)
		require.True(t, ok, "%v", err)
	}

	return stderr.String()
}

// The limit applies to one connection and without limits per address.
func TestCommandLimit(t *testing.T) {
	t.Parallel()

	srv := start(t, newApp, server.WithCommands(echo), server.WithRateLimit(0))
	client := dial(t, srv.addr)

	n := 0
	for ; n < 1000; n++ {
		why := refusal(t, client)
		if why != "" {
			assert.Contains(t, why, "too many commands")

			break
		}
	}

	assert.GreaterOrEqual(t, n, 60)
	assert.Less(t, n, 1000)

	// The app still opens.
	s := open(t, client)
	s.shows(t, "key=.")
}

func TestCommandTakesASlot(t *testing.T) {
	t.Parallel()

	srv := start(t, newApp, server.WithCommands(echo), server.WithMaxSessions(1))
	client := dial(t, srv.addr)

	s := open(t, dial(t, srv.addr))
	s.shows(t, "key=.")
	assert.Contains(t, refusal(t, client), "too many visitors")

	s.press(t, "q")
	assert.Equal(t, 0, s.exit(t))

	// Each command gives its slot back.
	for range 3 {
		require.Eventually(t, func() bool { return refusal(t, client) == "" }, wait, 5*time.Millisecond)
	}
}

func TestCommandPanic(t *testing.T) {
	t.Parallel()

	srv := start(t, newApp, server.WithMaxSessions(1), server.WithCommands(
		func(string, int, colorprofile.Profile) ([]byte, bool) { panic("no output") },
	))
	for range 2 {
		assert.Contains(t, refusal(t, dial(t, srv.addr)), "had a problem")
	}
}

func TestRefusedRequests(t *testing.T) {
	t.Parallel()

	srv := start(t, newApp)

	t.Run("local forwarding", func(t *testing.T) {
		t.Parallel()

		client := dial(t, srv.addr)

		_, err := client.Dial("tcp", srv.addr)

		var refused *gossh.OpenChannelError

		require.ErrorAs(t, err, &refused)
		assert.Equal(t, gossh.UnknownChannelType, refused.Reason)
	})
	t.Run("remote forwarding", func(t *testing.T) {
		t.Parallel()

		client := dial(t, srv.addr)

		_, err := client.Listen("tcp", "127.0.0.1:0")
		require.Error(t, err)
	})
	t.Run("socket forwarding", func(t *testing.T) {
		t.Parallel()

		client := dial(t, srv.addr)

		_, err := client.ListenUnix(filepath.Join(t.TempDir(), "socket"))
		require.Error(t, err)

		_, err = client.Dial("unix", "/var/run/docker.sock")
		require.Error(t, err)
	})
	t.Run("session requests", func(t *testing.T) {
		t.Parallel()

		client := dial(t, srv.addr)

		sess, err := client.NewSession()
		require.NoError(t, err)

		defer sess.Close()

		require.Error(t, sess.RequestSubsystem("sftp"))

		for _, name := range []string{"auth-agent-req@openssh.com", "x11-req", "unknown"} {
			ok, err := sess.SendRequest(name, true, nil)
			require.NoError(t, err)
			assert.False(t, ok, name)
		}
	})
	t.Run("environment", func(t *testing.T) {
		t.Parallel()

		client := dial(t, srv.addr)

		sess, err := client.NewSession()
		require.NoError(t, err)

		defer sess.Close()

		require.NoError(t, sess.Setenv("LANG", "C"))
		require.Error(t, sess.Setenv("LONG", strings.Repeat("x", 2000)))

		for range 30 {
			require.NoError(t, sess.Setenv("LANG", "C"))
		}

		require.Error(t, sess.Setenv("LANG", "C"))
	})
	t.Run("sessions on one connection", func(t *testing.T) {
		t.Parallel()

		client := dial(t, srv.addr)

		for range 2 {
			_, err := client.NewSession()
			require.NoError(t, err)
		}

		_, err := client.NewSession()

		var refused *gossh.OpenChannelError

		require.ErrorAs(t, err, &refused)
		assert.Equal(t, gossh.ResourceShortage, refused.Reason)
	})
}

// A client that resizes before it starts the app must not block its session.
func TestResizeBeforeStart(t *testing.T) {
	t.Parallel()

	srv := start(t, newApp)
	sess, err := dial(t, srv.addr).NewSession()
	require.NoError(t, err)

	var out buffer

	sess.Stdout = &out
	_, err = sess.StdinPipe()
	require.NoError(t, err)
	require.NoError(t, sess.RequestPty("xterm", 24, 80, nil))

	for range 5 {
		require.NoError(t, sess.WindowChange(30, 90))
	}

	require.NoError(t, sess.Shell())
	require.Eventually(t, func() bool { return strings.Contains(out.String(), "key=.") }, wait, 5*time.Millisecond)
}

func TestSessionLimit(t *testing.T) {
	t.Parallel()

	srv := start(t, newApp, server.WithMaxSessions(1))
	first := open(t, dial(t, srv.addr))
	first.shows(t, "key=.")

	second := open(t, dial(t, srv.addr))
	assert.Equal(t, 1, second.exit(t))
	assert.Contains(t, second.out.String(), "too many visitors")
	assert.NotContains(t, second.out.String(), "key=.")

	first.press(t, "q")
	assert.Equal(t, 0, first.exit(t))
	require.Eventually(t, func() bool {
		return strings.Contains(srv.logs.String(), "session ended")
	}, wait, 5*time.Millisecond)

	third := open(t, dial(t, srv.addr))
	third.shows(t, "key=.")
}

func TestRateLimit(t *testing.T) {
	t.Parallel()

	srv := start(t, newApp, server.WithRateLimit(2))
	for range 2 {
		s := open(t, dial(t, srv.addr))
		s.shows(t, "key=.")
	}

	s := open(t, dial(t, srv.addr))
	assert.Equal(t, 1, s.exit(t))
	assert.Contains(t, s.out.String(), "too many sessions")
}

func TestConnectionLimit(t *testing.T) {
	t.Parallel()

	// One session gives room for 8 connections from one address.
	srv := start(t, newApp, server.WithMaxSessions(1))
	config := &gossh.ClientConfig{HostKeyCallback: gossh.InsecureIgnoreHostKey()}

	var first *gossh.Client

	for i := range 8 {
		c := dial(t, srv.addr)
		if i == 0 {
			first = c
		}
	}

	_, err := gossh.Dial("tcp", srv.addr, config)
	require.Error(t, err)

	require.NoError(t, first.Close())
	require.Eventually(t, func() bool {
		c, err := gossh.Dial("tcp", srv.addr, config)
		if err != nil {
			return false
		}

		return c.Close() == nil
	}, wait, 20*time.Millisecond)
}

func TestTimeouts(t *testing.T) {
	t.Parallel()

	tcs := map[string]struct {
		opt  server.Option
		want string
	}{
		"idle":    {opt: server.WithIdleTimeout(500 * time.Millisecond), want: "because it was idle"},
		"session": {opt: server.WithSessionTimeout(500 * time.Millisecond), want: "reached its time limit"},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			srv := start(t, newApp, tc.opt)
			s := open(t, dial(t, srv.addr))
			assert.Equal(t, 0, s.exit(t))

			_, after, ok := strings.Cut(s.out.String(), leaveAltScreen)
			require.True(t, ok, "the terminal is not restored: %q", s.out)
			assert.Contains(t, after, tc.want)
			assert.NotContains(t, after, "Thanks")
		})
	}
}

// painter is an [app] that sends text around the renderer all the time, so the
// program always holds some of it.
type painter struct{ app }

const painted = "raw picture"

func (p painter) Init() tea.Cmd { return tea.Raw(painted) }

func (p painter) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(tea.RawMsg); ok {
		return p, tea.Raw(painted)
	}

	return p, nil
}

// When the server ends a session, the text that the program still holds must not
// follow the alternate screen.
func TestEndKeepsTheNormalScreenClean(t *testing.T) {
	t.Parallel()

	tcs := map[string]struct {
		opts []server.Option
		stop bool // whether to stop the server
		want string
	}{
		"stop":    {stop: true, want: "The server is restarting"},
		"idle":    {opts: []server.Option{server.WithIdleTimeout(time.Second)}, want: "because it was idle"},
		"session": {opts: []server.Option{server.WithSessionTimeout(time.Second)}, want: "reached its time limit"},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			srv := start(t, func(visitor.Facts) tea.Model { return painter{} }, tc.opts...)
			s := open(t, dial(t, srv.addr))
			s.shows(t, "key=.")
			s.shows(t, painted)

			if tc.stop {
				srv.stop()
			}

			assert.Equal(t, 0, s.exit(t))

			_, after, ok := strings.Cut(s.out.String(), leaveAltScreen)
			require.True(t, ok, "the terminal is not restored")
			assert.NotContains(t, after, painted)
			assert.Contains(t, after, tc.want)
		})
	}
}

func TestIdleTimeoutResets(t *testing.T) {
	t.Parallel()

	srv := start(t, newApp, server.WithIdleTimeout(time.Second))
	s := open(t, dial(t, srv.addr))
	s.shows(t, "key=.")

	begin := time.Now()
	ticker := time.NewTicker(200 * time.Millisecond)

	defer ticker.Stop()

	for range 10 {
		<-ticker.C
		s.press(t, "x")
	}

	assert.Equal(t, 0, s.exit(t))
	assert.Greater(t, time.Since(begin), 2500*time.Millisecond)
}

func TestIdleNotice(t *testing.T) {
	t.Parallel()

	const (
		iTerm  = "LC_TERMINAL=iTerm2" // which the SSH clients of many systems send
		notice = "\x1b]9;Pod eviction in 1 second: Press a key"

		focus, blur = "\x1b[I", "\x1b[O"

		// What Bubble Tea asks a terminal that it does not know, the answer of
		// one that supports notifications, and the start of the title in base64.
		query  = "\x1b]99;i=bubbletea:p=?;"
		answer = "\x1b]99;i=bubbletea:p=?;a=focus:p=title,body\x1b\\"
		title  = "UG9kIGV2aWN0aW9u"
	)

	begin := func(t *testing.T, env ...string) session {
		t.Helper()

		srv := start(t, newApp, server.WithIdleTimeout(2*time.Second))
		s := open(t, dial(t, srv.addr), env...)
		s.shows(t, "key=.")

		return s
	}

	t.Run("notifies again after input", func(t *testing.T) {
		t.Parallel()

		s := begin(t, iTerm)
		s.press(t, blur)
		s.shows(t, notice)
		s.press(t, "x")
		assert.Equal(t, 0, s.exit(t))
		assert.Equal(t, 2, strings.Count(s.out.String(), notice))
	})
	t.Run("does not notify a visitor who looks at the app", func(t *testing.T) {
		t.Parallel()

		s := begin(t, iTerm)
		s.press(t, focus)
		assert.Equal(t, 0, s.exit(t))
		assert.NotContains(t, s.out.String(), notice)
	})
	t.Run("asks an unknown terminal", func(t *testing.T) {
		t.Parallel()

		s := begin(t)
		s.shows(t, query)
		assert.NotContains(t, s.out.String(), title)
		s.press(t, answer)
		s.shows(t, title)
		assert.Equal(t, 0, s.exit(t))
		// The answer is not activity, so the timer does not start again.
		assert.Equal(t, 1, strings.Count(s.out.String(), title))
	})
	t.Run("prints nothing without support", func(t *testing.T) {
		t.Parallel()

		s := begin(t)
		assert.Equal(t, 0, s.exit(t))
		assert.Contains(t, s.out.String(), query)
		assert.NotContains(t, s.out.String(), "eviction")
		assert.NotContains(t, s.out.String(), title)
	})
}

func TestPanic(t *testing.T) {
	t.Parallel()

	tcs := map[string]struct {
		newModel func(visitor.Facts) tea.Model
		key      string
		log      string
	}{
		"in the app":         {newModel: newApp, key: "p", log: "panic"},
		"in the constructor": {newModel: func(visitor.Facts) tea.Model { panic("no app") }, log: "no app"},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			srv := start(t, tc.newModel)
			for range 2 {
				s := open(t, dial(t, srv.addr))
				if tc.key != "" {
					s.shows(t, "key=.")
					s.press(t, tc.key)
				}

				assert.Equal(t, 1, s.exit(t))
				assert.Contains(t, s.out.String(), "had a problem")
				assert.NotContains(t, s.out.String(), "Thanks")
			}

			srv.stop()
			assert.Contains(t, srv.logs.String(), tc.log)
		})
	}
}

func TestShutdown(t *testing.T) {
	t.Parallel()

	srv := start(t, newApp)
	s := open(t, dial(t, srv.addr))
	s.shows(t, "key=.")

	begin := time.Now()

	srv.stop()
	assert.Less(t, time.Since(begin), 4*time.Second)
	assert.Equal(t, 0, s.exit(t))

	_, after, ok := strings.Cut(s.out.String(), leaveAltScreen)
	require.True(t, ok, "the terminal is not restored: %q", s.out)
	assert.Contains(t, after, "The server is restarting")
	assert.NotContains(t, after, "Thanks")

	_, err := new(net.Dialer).DialContext(t.Context(), "tcp", srv.addr)
	require.Error(t, err)
}

func TestDisconnect(t *testing.T) {
	t.Parallel()

	srv := start(t, newApp)
	client := dial(t, srv.addr)
	s := open(t, client)
	s.shows(t, "key=.")
	require.NoError(t, client.Close())
	require.Eventually(t, func() bool {
		return strings.Contains(srv.logs.String(), "reason=disconnected")
	}, wait, 5*time.Millisecond)
}

// A client that closes its session must not keep a slot, even when its
// connection remains open.
func TestClosedSessionFreesItsSlot(t *testing.T) {
	t.Parallel()

	tcs := map[string]func(session) error{
		"channel": func(s session) error { return s.Close() },
		"input":   func(s session) error { return s.in.Close() },
	}
	for name, closeSession := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			srv := start(t, newApp, server.WithMaxSessions(1))
			client := dial(t, srv.addr)

			for i := range 3 {
				s := open(t, client)
				s.shows(t, "key=.")
				require.NoError(t, closeSession(s))
				require.Eventually(t, func() bool {
					return strings.Count(srv.logs.String(), "reason=disconnected") == i+1
				}, wait, 5*time.Millisecond)
			}
		})
	}
}

// The answers to the questions of the program must not reach the shell of a
// visitor who quits at once.
func TestQuitWaitsForTheTerminal(t *testing.T) {
	t.Parallel()

	const query, reply = "\x1b[5n", "\x1b[0n"

	srv := start(t, newApp)
	s := open(t, dial(t, srv.addr))
	s.shows(t, "key=.")
	s.press(t, "q")
	s.shows(t, query)
	assert.NotContains(t, srv.logs.String(), "session ended")
	s.press(t, "\x1b[?2026;2$y"+reply)
	assert.Equal(t, 0, s.exit(t))

	// The farewell follows the answer, and it is the last output.
	_, after, _ := strings.Cut(s.out.String(), query)
	assert.Regexp(t, `^Thanks for visiting[^\x1b]+$`, after)
}

// The notice of the idle timeout asks an unknown terminal a question in the
// middle of a session.
func TestQuitAfterNoticeWaitsForTheTerminal(t *testing.T) {
	t.Parallel()

	const query, reply = "\x1b[5n", "\x1b[0n"

	// The notice comes 3 seconds after the start, so the questions of the start
	// do not cause the wait.
	srv := start(t, newApp, server.WithIdleTimeout(6*time.Second))
	s := open(t, dial(t, srv.addr))
	s.shows(t, "\x1b]99;i=bubbletea:p=?;")
	s.press(t, "q")
	s.shows(t, query)
	assert.NotContains(t, srv.logs.String(), "session ended")
	s.press(t, "\x1b]99;i=bubbletea:p=?;a=focus:p=title,body\x1b\\"+reply)
	assert.Equal(t, 0, s.exit(t))

	// The farewell follows the answer, and it is the last output.
	_, after, _ := strings.Cut(s.out.String(), query)
	assert.Regexp(t, `^Thanks for visiting[^\x1b]+$`, after)
}

func TestHostKey(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "new", "host")
	first, err := server.HostKey(path)
	require.NoError(t, err)

	info, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())

	info, err = os.Stat(filepath.Dir(path))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o700), info.Mode().Perm())

	second, err := server.HostKey(path)
	require.NoError(t, err)
	assert.Equal(t, first.PublicKey().Marshal(), second.PublicKey().Marshal())

	invalid := filepath.Join(dir, "invalid")
	require.NoError(t, os.WriteFile(invalid, []byte("not a key"), 0o600))

	_, err = server.HostKey(invalid)
	require.ErrorContains(t, err, invalid)
}
