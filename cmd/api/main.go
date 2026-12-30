// Command api runs the public API.
package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/toomanyeduardos/rolabox-backend/internal/platform/config"
	"github.com/toomanyeduardos/rolabox-backend/internal/platform/health"
	"github.com/toomanyeduardos/rolabox-backend/internal/platform/httpserver"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// ctx ends when the program is asked to stop: Ctrl+C sends an interrupt, and hosts send SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, logger)
	stop()

	if err != nil {
		logger.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

// run holds everything main does that can fail, so that errors are handled in one place.
func run(ctx context.Context, logger *slog.Logger) error {
	addr, err := config.Address(os.Getenv)
	if err != nil {
		return err
	}

	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(ctx, "tcp", addr)
	if err != nil {
		return err
	}

	return httpserver.Run(ctx, logger, listener, routes())
}

// routes says which code answers which path.
func routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health.Handle)
	return mux
}
