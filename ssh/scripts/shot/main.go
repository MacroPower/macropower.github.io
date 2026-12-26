// Command shot shows a change of the app without a person at the terminal. It
// builds and starts the server, sends keys to the app in tmux, and writes the
// screen after each step to stdout. Run it in the directory of the module:
//
//	go run ./scripts/shot -size 80x24 ':pods' Enter j s
//
// It needs tmux and ssh. Its server, its host key, and its tmux are its own, so
// many copies can run at the same time.
package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/charmbracelet/x/ansi"
)

const usage = `usage: shot [flags] [step ...]

Each step is one argument of tmux send-keys: the name of a key, such as Enter,
Down, or C-k, or a text to type, such as ':pods'. The command writes the first
screen, and then the screen after each step.

`

const (
	poll = 50 * time.Millisecond

	// StartPatience and keyPatience are how long the app has for its first
	// screen, and for its answer to a step.
	startPatience = 15 * time.Second
	keyPatience   = 2 * time.Second

	// Longest is how long the screen can change after a step. A screen that
	// still changes then, such as a clip, gets its capture anyway.
	longest = 15 * time.Second

	// StopPatience is how long the server can take to end its sessions.
	stopPatience = 10 * time.Second
)

func main() {
	// Without the signal for a closed pipe, a reader such as head ends this
	// process before it can stop the server and tmux.
	ctx, stop := signal.NotifyContext(context.Background(),
		os.Interrupt, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGPIPE)
	err := run(ctx, os.Args[1:], os.Stdout, os.Stderr)

	stop()

	switch {
	case errors.Is(err, flag.ErrHelp):
	case err != nil:
		fmt.Fprintf(os.Stderr, "shot: %v\n", err)
		os.Exit(1)
	}
}

// run writes the screens to out. It writes usage, the errors of the build, and
// the warnings and errors of the server to logs.
func run(ctx context.Context, args []string, out, logs io.Writer) error {
	flags := flag.NewFlagSet("shot", flag.ContinueOnError)
	flags.SetOutput(logs)

	flags.Usage = func() {
		_, _ = io.WriteString(logs, usage) //nolint:errcheck // Nothing is left to do.

		flags.PrintDefaults()
	}

	size := flags.String("size", "80x24,160x45", "`sizes` of the window, each in a session of its own")
	settle := flags.Duration("settle", 300*time.Millisecond,
		"how long the screen must not change before a capture, such as 5s to wait for a pod")
	color := flags.Bool("color", false, "keep the escape codes of the colors, which show the selected row")

	err := flags.Parse(args)
	if err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}

	sizes := strings.Split(*size, ",")
	for _, s := range sizes {
		cols, rows, _ := strings.Cut(s, "x")
		if !positive(cols) || !positive(rows) {
			return fmt.Errorf("-size %q is not a list such as 80x24,160x45", *size)
		}
	}

	for _, name := range []string{"tmux", "ssh"} {
		_, err := exec.LookPath(name)
		if err != nil {
			return fmt.Errorf("find %s: %w", name, err)
		}
	}

	// The name of a socket can hold about 100 bytes, and the temporary
	// directory of the caller can be longer than that.
	dir, err := os.MkdirTemp("/tmp", fmt.Sprintf("shot-%d-", os.Getpid()))
	if err != nil {
		return fmt.Errorf("create a directory: %w", err)
	}

	defer os.RemoveAll(dir)

	addr, stop, err := serve(ctx, dir, logs)
	if err != nil {
		return err
	}

	defer stop()

	for i, s := range sizes {
		err := shoot(ctx, session{
			// The list can hold a size twice, and the tmux of the first one
			// can still be ending when the second one starts.
			socket: filepath.Join(dir, strconv.Itoa(i)),
			size:   s,
			settle: *settle,
			color:  *color,
			out:    out,
		}, addr, flags.Args())
		if err != nil {
			return fmt.Errorf("%s: %w", s, err)
		}
	}

	return nil
}

func positive(s string) bool {
	n, err := strconv.Atoi(s)

	return err == nil && n > 0
}

var (
	address = regexp.MustCompile(`msg="server started" address=(\S+)`)

	errStart = errors.New("the server did not start")
	errEnded = errors.New("the session ended")
)

// serve builds the server in dir and starts it on a port that the kernel
// chooses. The address is from the log line of that server, so the screens
// never come from another server. The caller must call stop when the error is
// nil.
func serve(ctx context.Context, dir string, logs io.Writer) (string, func(), error) {
	bin := filepath.Join(dir, "server")

	build := exec.CommandContext(ctx, "go", "build", "-o", bin, ".") //nolint:gosec // The path is from MkdirTemp.
	build.Stdout, build.Stderr = logs, logs
	// Go does not remove its work directory when the end of ctx kills it, so
	// the directory must be in dir.
	build.Env = append(os.Environ(), "GOTMPDIR="+dir)
	// The end of ctx must also kill the compilers and the linker, which are
	// children of Go. They are in the process group of the build.
	build.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	build.Cancel = func() error { return syscall.Kill(-build.Process.Pid, syscall.SIGKILL) }

	err := build.Run()
	if err != nil {
		return "", nil, fmt.Errorf("build the server: %w", err)
	}

	ctx, cancel := context.WithCancel(ctx)

	//nolint:gosec // This is the server from the build.
	server := exec.CommandContext(ctx, bin, "-addr", "127.0.0.1:0", "-key", filepath.Join(dir, "host"))
	server.Cancel = func() error { return server.Process.Signal(syscall.SIGTERM) }
	server.WaitDelay = stopPatience

	pipe, err := server.StderrPipe()
	if err == nil {
		err = server.Start()
	}

	if err != nil {
		cancel()

		return "", nil, fmt.Errorf("start the server: %w", err)
	}

	started := make(chan string, 1)
	ended := make(chan struct{})

	go func() {
		defer close(ended)

		watch(pipe, started, logs)
	}()

	stop := func() {
		cancel()
		<-ended

		_ = server.Wait() //nolint:errcheck // The signal causes an error.
	}

	select {
	case addr := <-started:
		return addr, stop, nil
	case <-ended:
		stop()

		return "", nil, errStart
	}
}

// watch reads the log of the server until its end. It sends the address of the
// server to started, and copies each line that is not of the level INFO to w.
func watch(log io.Reader, started chan<- string, w io.Writer) {
	// A scanner stops at a line that is too long, such as the stack of a
	// panic, and then the server blocks.
	for r := bufio.NewReader(log); ; {
		line, err := r.ReadString('\n')
		if m := address.FindStringSubmatch(line); m != nil {
			started <- m[1]
		} else if !strings.Contains(line, " level=INFO ") {
			_, _ = io.WriteString(w, line) //nolint:errcheck // The server must not block.
		}

		if err != nil {
			return
		}
	}
}

// session is one session of the app in a tmux server of its own.
type session struct {
	out    io.Writer
	socket string
	size   string
	settle time.Duration
	color  bool
}

// screen is what the window shows. The escape codes and the position of the
// cursor are parts of it, because some keys change nothing else.
type screen struct {
	text  string // with escape codes
	state string // from stateFormat
}

// stateFormat makes tmux print whether the session ended, and the position of
// the cursor.
const stateFormat = "#{?pane_dead,dead,alive} #{cursor_x},#{cursor_y}"

// dead reports whether the session ended.
func (s screen) dead() bool { return strings.HasPrefix(s.state, "dead") }

func (s screen) blank() bool { return strings.TrimSpace(ansi.Strip(s.text)) == "" }

// shoot opens the app at addr, takes the steps, and writes each screen.
func shoot(ctx context.Context, s session, addr string, steps []string) error {
	// The signal that ends ctx must not end the command that stops tmux.
	defer s.tmux(context.WithoutCancel(ctx), "kill-server") //nolint:errcheck // It might have ended.

	err := s.open(ctx, addr)
	if err != nil {
		return err
	}

	now, _, err := s.wait(ctx, screen{}, startPatience)
	if err != nil {
		return err
	}

	if now.dead() {
		return fmt.Errorf("%w before the first screen:\n%s", errEnded, ansi.Strip(now.text))
	}

	if now.blank() {
		return fmt.Errorf("the window was blank for %s", startPatience)
	}

	err = s.print("start", now)
	if err != nil {
		return err
	}

	for _, step := range steps {
		if now.dead() {
			return fmt.Errorf("%w before the step %q", errEnded, step)
		}

		_, err := s.tmux(ctx, "send-keys", "--", escape(step))
		if err != nil {
			return err
		}

		next, changed, err := s.wait(ctx, now, keyPatience)
		if err != nil {
			return err
		}

		title := step
		if !changed {
			title += " (no change)"
		}

		if next.dead() {
			title += " (the session ended)"
		}

		err = s.print(title, next)
		if err != nil {
			return err
		}

		now = next
	}

	return nil
}

// open starts tmux with an SSH client in it. It reads neither the settings of
// tmux nor those of ssh, so every person sees the same screens.
func (s session) open(ctx context.Context, addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("read the address of the server: %w", err)
	}

	cols, rows, _ := strings.Cut(s.size, "x")
	_, err = s.tmux(ctx, "start-server",
		";", "set-option", "-g", "default-terminal", "tmux-256color",
		";", "set-option", "-g", "status", "off",
		";", "set-option", "-g", "remain-on-exit", "on",
		// The message of tmux about the end scrolls the first line out of
		// the window, which is where the app says goodbye.
		";", "set-option", "-g", "remain-on-exit-format", "",
		";", "new-session", "-d", "-x", cols, "-y", rows,
		"ssh", "-F", "none", "-p", port, "-l", "visitor",
		"-o", "BatchMode=yes",
		"-o", "LogLevel=ERROR",
		"-o", "StrictHostKeyChecking=no",
		"-o", "UserKnownHostsFile=/dev/null",
		host,
	)

	return err
}

// wait returns the screen after it did not change for the settle time, and
// whether it differs from before. When the screen does not change or is blank,
// wait gives the app at least patience.
func (s session) wait(ctx context.Context, before screen, patience time.Duration) (screen, bool, error) {
	start := time.Now()
	last, since, changed := before, start, false

	for {
		now, err := s.capture(ctx)
		if err != nil {
			return screen{}, false, err
		}

		if now != last {
			last, since, changed = now, time.Now(), true
		}

		quiet := s.settle
		if !changed || (now.blank() && !now.dead()) {
			quiet = max(quiet, patience)
		}

		if time.Since(since) >= quiet || time.Since(start) >= max(longest, 2*s.settle) {
			return now, now != before, nil
		}

		select {
		case <-ctx.Done():
			return screen{}, false, fmt.Errorf("wait for the screen: %w", context.Cause(ctx))
		case <-time.After(poll):
		}
	}
}

func (s session) capture(ctx context.Context) (screen, error) {
	out, err := s.tmux(ctx, "capture-pane", "-p", "-e",
		";", "display-message", "-p", stateFormat)
	if err != nil {
		return screen{}, err
	}

	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	last := len(lines) - 1

	return screen{text: strings.Join(lines[:last], "\n"), state: lines[last]}, nil
}

func (s session) print(title string, now screen) error {
	text := now.text
	if s.color {
		text += ansi.ResetStyle
	} else {
		lines := strings.Split(ansi.Strip(text), "\n")
		for i, line := range lines {
			lines[i] = strings.TrimRight(line, " ")
		}

		text = strings.TrimRight(strings.Join(lines, "\n"), "\n")
	}

	_, err := fmt.Fprintf(s.out, "== %s: %s\n%s\n", s.size, title, text)
	if err != nil {
		return fmt.Errorf("write a screen: %w", err)
	}

	return nil
}

// tmux runs a command on the tmux server of the session.
func (s session) tmux(ctx context.Context, args ...string) (string, error) {
	// With -u, captures keep the characters that are not ASCII in any locale.
	//nolint:gosec // The arguments are from the person who runs the command.
	cmd := exec.CommandContext(ctx, "tmux", append([]string{"-u", "-f", "/dev/null", "-S", s.socket}, args...)...)
	cmd.Env = slices.DeleteFunc(os.Environ(), func(v string) bool { return strings.HasPrefix(v, "TMUX") })

	out, err := cmd.Output()
	if err != nil {
		if e, ok := errors.AsType[*exec.ExitError](err); ok {
			err = fmt.Errorf("%w: %s", err, bytes.TrimSpace(e.Stderr))
		}

		return "", fmt.Errorf("run tmux %s: %w", args[0], err)
	}

	return string(out), nil
}

// escape keeps tmux from reading a final semicolon as the end of the command.
func escape(step string) string {
	if text, ok := strings.CutSuffix(step, ";"); ok {
		return text + `\;`
	}

	return step
}
