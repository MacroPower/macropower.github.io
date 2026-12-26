package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	gossh "golang.org/x/crypto/ssh"
)

const (
	// StartWait is how long the server can take to start, and how long it can take
	// to open one session.
	startWait = 15 * time.Second

	// ReplyWait is how long the server can take to show the result of a key, and
	// how long it can draw after the last key of a step.
	replyWait = time.Minute

	// QuietTime is how long the server must send nothing before a step ends.
	quietTime = 500 * time.Millisecond
)

var (
	errGone = errors.New("the server closed the session")

	// Terminals holds the replies to XTVERSION, by the values of the flag.
	terminals = map[string]string{
		"kitty": "kitty(0.51.1)",
		"xterm": "XTerm(412)",
	}

	// Steps use the parts of the app that need the most memory.
	steps = []step{
		{name: "list", acts: []act{{keys: ":posts\r", want: title("posts")}}},
		{name: "post", acts: []act{{keys: "/" + post + "\r\r", want: title(post)}}},
		// Go to the end of the post and back, past all its pictures.
		{name: "scroll", acts: []act{
			{keys: "j", times: 500, want: postEnd},
			{keys: "k", times: 500, want: postStart},
		}},
		{name: "help", acts: []act{{keys: "?", want: title("help")}, {keys: "?", want: title(post)}}},
		{name: "secrets", acts: []act{
			{keys: ":secrets\r", want: title("secrets")},
			{keys: "y", want: title("yaml")},
			{keys: "x", want: "hunter2"}, // the decoded password
			{keys: "\x1b", want: title("secrets")},
		}},
		{name: "shell", acts: []act{
			{keys: ":pods\r", want: title("pods")},
			{keys: "jjs", want: title("shell")},
			// These fill the window row by row. The quotes make the output of the echo
			// differ from its input.
			{keys: "echo load\r", times: 120},
			{keys: "echo fu''ll\r", want: "full"},
			{keys: "cat posts/*\r", want: "the output is too long"},
			{keys: "cat posts/*\r", times: 40},
			{keys: "echo do''ne\r", want: "done"},
			{keys: "\x04", want: title("pods")},
		}},
	}
)

// The post that the load reads, and texts that show only at its start and at
// its end.
const (
	post      = "introducing-kat"
	postStart = "min read"
	postEnd   = "santhosh"
)

// step is a part of the load.
type step struct {
	name string
	acts []act
}

// act sends keys to every session, and then waits for a text in the output of
// each one. The text shows that the keys did what the load expects.
type act struct {
	keys string

	// Want is the text. Without it, the act waits only for the gap of the
	// [users], so a later act must show that the keys worked.
	want string

	// Times is how often to send the keys, and 0 is one time. When every session
	// shows want earlier, the act stops.
	times int
}

// title is the title of the window while the app shows a view.
func title(view string) string { return "jacobcolvin.com " + view + "\a" }

// users are visitors who all do the same at the same time.
type users struct {
	addr     string
	key      gossh.PublicKey // of the server
	terminal string          // a key of terminals

	sessions []*session

	count, width, height int
	gap                  time.Duration // the wait after keys that repeat
}

// play opens the sessions and runs the steps. It calls report after each one
// with its error, and stops when report returns an error.
func (u *users) play(ctx context.Context, report func(step string, err error) error) error {
	err := report("start", u.open(ctx))
	if err != nil {
		return err
	}

	for _, s := range steps {
		err = report(s.name, u.do(ctx, s))
		if err != nil {
			return err
		}
	}

	return nil
}

func (u *users) close() {
	for _, s := range u.sessions {
		_ = s.client.Close() //nolint:errcheck // The server can be gone.
	}
}

// pictures counts the pictures that the server sent in full.
func (u *users) pictures() int {
	n := 0
	for _, s := range u.sessions {
		n += int(s.pictures.Load())
	}

	return n
}

// open connects every session, and waits until each one shows the app.
func (u *users) open(ctx context.Context) error {
	deadline := time.Now().Add(startWait)

	for len(u.sessions) < u.count {
		s, err := u.connect(ctx)

		switch {
		case err == nil:
			u.sessions = append(u.sessions, s)
		case len(u.sessions) == 0 && time.Now().Before(deadline):
			// The first connection can come before the server listens.
			err = pause(ctx, 100*time.Millisecond)
			if err != nil {
				return err
			}

		default:
			return fmt.Errorf("session %d: %w", len(u.sessions)+1, err)
		}
	}

	return u.settle(ctx)
}

// connect opens one session, which then waits until it shows the app.
func (u *users) connect(ctx context.Context) (*session, error) {
	ctx, cancel := context.WithTimeout(ctx, startWait)
	defer cancel()

	conn, err := new(net.Dialer).DialContext(ctx, "tcp", u.addr)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}

	// The SSH client does not take a context. When the server does not answer,
	// only the end of the connection stops the client.
	stop := context.AfterFunc(ctx, func() {
		_ = conn.Close() //nolint:errcheck // connect reports the error.
	})

	s, err := u.start(conn)
	if !stop() {
		return nil, fmt.Errorf("connect: %w", ctx.Err())
	}

	if err != nil {
		_ = conn.Close() //nolint:errcheck // The server can be gone.

		return nil, err
	}

	return s, nil
}

// start opens a session on conn.
func (u *users) start(conn net.Conn) (*session, error) {
	c, chans, reqs, err := gossh.NewClientConn(conn, u.addr, &gossh.ClientConfig{
		User:            "load",
		HostKeyCallback: gossh.FixedHostKey(u.key),
	})
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}

	s := &session{
		client: gossh.NewClient(c, chans, reqs), version: terminals[u.terminal], gone: make(chan struct{}),
	}

	err = s.start(u.width, u.height, title("home"))
	if err != nil {
		return nil, err
	}

	return s, nil
}

func (u *users) do(ctx context.Context, s step) error {
	for _, a := range s.acts {
		err := u.act(ctx, a)
		if err != nil {
			return err
		}
	}

	return u.settle(ctx)
}

func (u *users) act(ctx context.Context, a act) error {
	for _, s := range u.sessions {
		s.expect(a.want)
	}

	for i := range max(1, a.times) {
		if i > 0 && a.want != "" && u.shown() {
			return nil
		}

		for _, s := range u.sessions {
			err := s.press(a.keys)
			if err != nil {
				return err
			}
		}

		if a.times > 1 {
			err := pause(ctx, u.gap)
			if err != nil {
				return err
			}
		}
	}

	return u.await(ctx)
}

// shown reports whether every session shows the text that it waits for.
func (u *users) shown() bool {
	return !slices.ContainsFunc(u.sessions, func(s *session) bool {
		want, _ := s.waits()

		return want != ""
	})
}

// await waits until every session shows the text that it waits for.
func (u *users) await(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, replyWait)
	defer cancel()

	for i, s := range u.sessions {
		want, seen := s.waits()
		if want == "" {
			continue
		}

		select {
		case <-seen:
		case <-s.gone:
			return fmt.Errorf("session %d: %w", i+1, errGone)
		case <-ctx.Done():
			return fmt.Errorf("session %d did not show %q: %w", i+1, want, ctx.Err())
		}
	}

	return nil
}

// settle waits until the server has drawn everything.
func (u *users) settle(ctx context.Context) error {
	err := u.await(ctx)
	if err != nil {
		return err
	}

	start := time.Now()

	for {
		last := start

		for i, s := range u.sessions {
			select {
			case <-s.gone:
				return fmt.Errorf("session %d: %w", i+1, errGone)
			default:
			}

			at := time.Unix(0, s.last.Load())
			if at.After(last) {
				last = at
			}
		}

		switch {
		case time.Since(last) >= quietTime:
			return nil
		case time.Since(start) >= replyWait:
			return errors.New("the server does not stop drawing")
		}

		err := pause(ctx, 20*time.Millisecond)
		if err != nil {
			return err
		}
	}
}

func pause(ctx context.Context, d time.Duration) error {
	select {
	case <-time.After(d):
		return nil
	case <-ctx.Done():
		return fmt.Errorf("stopped: %w", ctx.Err())
	}
}

// session is one visitor. It answers the questions that the app asks its
// terminal.
type session struct {
	client  *gossh.Client
	in      io.Writer // guarded by mu
	version string    // the reply to XTVERSION

	seen chan struct{} // closes when want shows, guarded by mu
	gone chan struct{} // closes when the session ends
	want string        // guarded by mu

	last     atomic.Int64 // the time of the last output, in nanoseconds
	pictures atomic.Int64
	mu       sync.Mutex
}

// start runs the app in a new session, and makes the session wait for want.
func (s *session) start(width, height int, want string) error {
	sess, err := s.client.NewSession()
	if err != nil {
		return fmt.Errorf("open a session: %w", err)
	}

	in, inErr := sess.StdinPipe()
	out, outErr := sess.StdoutPipe()

	err = errors.Join(inErr, outErr, sess.RequestPty("xterm-256color", height, width, nil))
	if err != nil {
		return fmt.Errorf("request a terminal: %w", err)
	}

	s.in, s.want, s.seen = in, want, make(chan struct{})

	err = sess.Shell()
	if err != nil {
		return fmt.Errorf("start the app: %w", err)
	}

	go s.read(out)

	return nil
}

// expect makes the session wait for want in the output that follows.
func (s *session) expect(want string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.want, s.seen = want, make(chan struct{})
}

func (s *session) press(keys string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, err := io.WriteString(s.in, keys)
	if err != nil {
		return fmt.Errorf("%w: %w", errGone, err)
	}

	return nil
}

// waits returns the text that the session waits for, and a channel that closes
// when it shows.
func (s *session) waits() (string, <-chan struct{}) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.want, s.seen
}

// read takes the output until the session ends.
func (s *session) read(out io.Reader) {
	defer close(s.gone)

	var (
		buf  = make([]byte, 64<<10)
		text []byte // the end of the earlier output, and then the new output
	)

	for {
		n, err := out.Read(buf)
		old := len(text)
		text = append(text, buf[:n]...)

		if n > 0 {
			s.last.Store(time.Now().UnixNano())
			s.handle(text, old)
		}

		if err != nil {
			return
		}

		// A text can start in one read and end in a later one.
		text = slices.Delete(text, 0, max(0, len(text)-256))
	}
}

// handle takes output that is new after its first old bytes.
func (s *session) handle(text []byte, old int) {
	count := func(part string) int { return bytes.Count(text[max(0, old-len(part)+1):], []byte(part)) }

	// Only the first chunk of a picture in the Kitty protocol holds the action.
	s.pictures.Add(int64(count("a=T")))

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.want != "" && count(s.want) > 0 {
		s.want = ""

		close(s.seen)
	}

	for _, a := range [...][2]string{
		{"\x1b[>0q", "\x1bP>|" + s.version + "\x1b\\"},
		{"\x1b[>q", "\x1bP>|" + s.version + "\x1b\\"},
		{"\x1bP+q524742\x1b\\", "\x1bP1+r524742=38\x1b\\"}, // 24-bit color
		{"a=q", "\x1b_Gi=7577;OK\x1b\\"},                   // the Kitty graphics protocol
		{"\x1b[c", "\x1b[?62;c"},
	} {
		if count(a[0]) > 0 {
			_, _ = io.WriteString(s.in, a[1]) //nolint:errcheck // The next read fails too.
		}
	}
}
