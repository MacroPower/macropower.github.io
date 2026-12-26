// Command load measures the peak memory of the SSH server under load. It runs
// an image of ssh/Dockerfile in Docker with the limits of the production
// container, and uses the app in many sessions at the same time. After each
// step, it prints the memory.peak and the oom_kill of the container, and how
// many pictures the server sent in full. All the numbers count from the start.
package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	gossh "golang.org/x/crypto/ssh"
)

// The sizes of a window that the app draws. It shows only a notice in a smaller
// window, and the server makes a larger one smaller.
const (
	minWidth, maxWidth   = 60, 300
	minHeight, maxHeight = 20, 100
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:], os.Stdout)

	stop()

	switch {
	case errors.Is(err, flag.ErrHelp):
	case err != nil:
		fmt.Fprintf(os.Stderr, "load: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, w io.Writer) error {
	flags := flag.NewFlagSet("load", flag.ContinueOnError)
	image := flags.String("image", "tui-load", "`image` of the server")
	sessions := flags.Int("sessions", 20, "how many sessions to open")
	width := flags.Int("width", maxWidth, fmt.Sprintf("columns of each window, from %d to %d", minWidth, maxWidth))
	height := flags.Int("height", maxHeight, fmt.Sprintf("rows of each window, from %d to %d", minHeight, maxHeight))
	terminal := flags.String("terminal", "kitty", "kitty, which gets full pictures, or xterm, which gets half blocks")

	err := flags.Parse(args)
	if err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}

	switch {
	case flags.NArg() > 0:
		return fmt.Errorf("unexpected argument %q", flags.Arg(0))
	case *sessions < 1:
		return errors.New("-sessions must be 1 or more")
	case *width < minWidth || *width > maxWidth:
		return fmt.Errorf("-width must be from %d to %d", minWidth, maxWidth)
	case *height < minHeight || *height > maxHeight:
		return fmt.Errorf("-height must be from %d to %d", minHeight, maxHeight)
	case terminals[*terminal] == "":
		return fmt.Errorf("unknown -terminal %q", *terminal)
	}

	key, secret, err := newHostKey()
	if err != nil {
		return err
	}

	c, err := startContainer(ctx, *image, secret, *sessions)
	if err != nil {
		return err
	}

	defer c.remove(context.WithoutCancel(ctx))

	u := &users{
		addr: c.addr, key: key, terminal: *terminal,
		count: *sessions, width: *width, height: *height, gap: 40 * time.Millisecond,
	}
	defer u.close()

	rowf(w, "%d sessions of %d by %d in %s, %s of memory", *sessions, *width, *height, *terminal, memory)
	rowf(w, "%-10s %11s %8s %8s", "step", "memory.peak", "oom_kill", "pictures")

	return u.play(ctx, func(step string, err error) error {
		return c.report(ctx, w, step, u.pictures(), err)
	})
}

// rowf prints a line of the results.
func rowf(w io.Writer, format string, args ...any) {
	fmt.Fprintf(w, format+"\n", args...) //nolint:errcheck // Nobody reads the numbers then.
}

// report prints the numbers after a step. When err stopped the step, it returns
// an error that says why.
func (c *container) report(ctx context.Context, w io.Writer, step string, pictures int, err error) error {
	var s stats

	if err == nil {
		s, err = c.stats(ctx)
	}

	switch {
	case err == nil:
		rowf(w, "%-10s %7d MiB %8d %8d", step, s.peak>>20, s.kills, pictures)
	case ctx.Err() != nil:
		return fmt.Errorf("stopped in the step %s", step)
	case c.killed(ctx):
		// Docker removes the cgroup, which holds the peak, with the process.
		rowf(w, "%-10s %11s %8d %8d", step, "-", 1, pictures)

		return fmt.Errorf("the server ran out of memory in the step %s", step)

	default:
		return fmt.Errorf("step %s: %w\n%s", step, err, c.logs(context.WithoutCancel(ctx)))
	}

	return nil
}

// newHostKey returns the public part of a new host key, and the private part
// in the format that the server reads.
func newHostKey() (gossh.PublicKey, string, error) {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, "", fmt.Errorf("make a host key: %w", err)
	}

	key, err := gossh.NewPublicKey(public)
	if err != nil {
		return nil, "", fmt.Errorf("make a host key: %w", err)
	}

	block, err := gossh.MarshalPrivateKey(private, "")
	if err != nil {
		return nil, "", fmt.Errorf("encode the host key: %w", err)
	}

	return key, string(pem.EncodeToMemory(block)), nil
}
