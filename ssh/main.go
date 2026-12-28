// Command ssh serves jacobcolvin.com as a terminal app over SSH. It reads the
// files of the Hugo site when it starts, so restart it to show new content.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	gossh "golang.org/x/crypto/ssh"

	"github.com/MacroPower/macropower.github.io/ssh/content"
	"github.com/MacroPower/macropower.github.io/ssh/server"
	"github.com/MacroPower/macropower.github.io/ssh/ui"
)

// memoryLimit is where the garbage collector starts to work harder, in bytes.
// Without a limit, the server holds two to three times the memory that it uses.
const memoryLimit = 512 << 20

func main() {
	if os.Getenv("GOMEMLIMIT") == "" {
		debug.SetMemoryLimit(memoryLimit)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:], os.Stderr)

	stop()

	switch {
	case errors.Is(err, flag.ErrHelp):
	case err != nil:
		fmt.Fprintf(os.Stderr, "ssh: %v\n", err)
		os.Exit(1)
	}
}

// run serves the site until ctx is done. It writes logs and usage to w.
func run(ctx context.Context, args []string, w io.Writer) error {
	flags := flag.NewFlagSet("ssh", flag.ContinueOnError)
	flags.SetOutput(w)

	addr := flags.String("addr", "127.0.0.1:2222", "`address` to listen on")
	site := flags.String("site", "..", "`directory` that holds hugo.toml")
	key := flags.String("key", ".ssh/host_ed25519", "host key `file`, created when absent")
	keyEnv := flags.String("key-env", "", "environment `variable` that holds the host key, instead of -key")
	idle := flags.Duration("idle-timeout", 30*time.Minute, "end a session after this long without input")
	limit := flags.Duration("session-timeout", 4*time.Hour, "end a connection after this long")
	sessions := flags.Int("max-sessions", 100, "how many sessions can be open at the same time")
	stateAddr := flags.String("state-addr", "", "`address` that serves the state for -state-env over HTTP")
	stateEnv := flags.String("state-env", "", "environment `variable` that holds the state of the previous run")
	rate := flags.Int("rate", 30, "how many sessions one address can start in a minute, or 0 for no limits per address")

	err := flags.Parse(args)
	if err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}

	switch {
	case flags.NArg() > 0:
		return fmt.Errorf("unexpected argument %q: run with -h to list the flags", flags.Arg(0))
	case *idle <= 0 || *limit <= 0:
		return errors.New("-idle-timeout and -session-timeout must be more than zero")
	case *sessions < 1:
		return errors.New("-max-sessions must be 1 or more")
	case *rate < 0:
		return errors.New("-rate must be 0 or more")
	}

	log := slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{ReplaceAttr: dropAddresses}))
	slog.SetDefault(log)

	pages, err := content.Load(os.DirFS(*site))
	if errors.Is(err, content.ErrNoSite) {
		return fmt.Errorf("no site in %s: set -site to the directory that holds hugo.toml: %w", *site, err)
	}

	if err != nil {
		return fmt.Errorf("load the site in %s: %w", *site, err)
	}

	signer, err := hostKey(*key, *keyEnv)
	if err != nil {
		return err
	}

	app := ui.New(pages)

	if state := os.Getenv(*stateEnv); state != "" {
		// Another program stored the state, so a bad one must not stop the site.
		err := app.Restore(state)
		if err != nil {
			log.WarnContext(ctx, "state ignored", slog.Any("error", err))
		}
	}

	if *stateAddr != "" {
		stop, err := serveState(ctx, *stateAddr, app.State)
		if err != nil {
			return err
		}

		defer stop()
	}

	ln, err := new(net.ListenConfig).Listen(ctx, "tcp", *addr)
	if err != nil {
		return fmt.Errorf("%w: set -addr to a free address, such as 127.0.0.1:2223", err)
	}

	log.InfoContext(ctx, "server started",
		slog.String("address", ln.Addr().String()),
		slog.Int("posts", len(pages.Posts)),
		slog.Int("projects", len(pages.Projects)),
	)

	return server.New(signer, app.Model,
		server.WithCommands(app.Run),
		server.WithIdleTimeout(*idle),
		server.WithSessionTimeout(*limit),
		server.WithMaxSessions(*sessions),
		server.WithRateLimit(*rate),
	).Serve(ctx, ln)
}

// hostKey returns the key in the environment variable env, or the key in the
// file at path when env is empty.
func hostKey(path, env string) (gossh.Signer, error) {
	if env != "" {
		signer, err := server.HostKeyFromEnv(env)
		if err != nil {
			return nil, fmt.Errorf("%w: set it to a private key without a passphrase", err)
		}

		return signer, nil
	}

	signer, err := server.HostKey(path)
	if err != nil {
		return nil, fmt.Errorf(
			"%w: set -key to a private key without a passphrase, or to a new file in a directory that you can write to",
			err,
		)
	}

	return signer, nil
}

// dropAddresses removes the attribute that the ssh package adds to its own
// log lines and that holds the address of a visitor.
func dropAddresses(_ []string, a slog.Attr) slog.Attr {
	if a.Key == "remote" {
		return slog.Attr{}
	}

	return a
}
