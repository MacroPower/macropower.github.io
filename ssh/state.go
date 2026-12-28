package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"time"
)

// serveState answers every HTTP request to addr with the result of state. The
// function that it returns stops that.
func serveState(ctx context.Context, addr string, state func() string) (func(), error) {
	ln, err := new(net.ListenConfig).Listen(ctx, "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("%w: set -state-addr to a free address, such as 127.0.0.1:8080", err)
	}

	srv := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, err := io.WriteString(w, state())
			if err != nil {
				slog.WarnContext(ctx, "state not sent", slog.Any("error", err))
			}
		}),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go srv.Serve(ln) //nolint:errcheck // It ends only when stop closes it.

	slog.InfoContext(ctx, "state server started", slog.String("address", ln.Addr().String()))

	return func() { srv.Close() }, nil //nolint:errcheck,gosec // The process ends.
}
