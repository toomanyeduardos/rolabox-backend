// Command api runs the public API.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/toomanyeduardos/rolabox-backend/internal/platform/apikey"
	"github.com/toomanyeduardos/rolabox-backend/internal/platform/config"
	"github.com/toomanyeduardos/rolabox-backend/internal/platform/health"
	"github.com/toomanyeduardos/rolabox-backend/internal/platform/httpserver"
	"github.com/toomanyeduardos/rolabox-backend/internal/platform/problem"
	"github.com/toomanyeduardos/rolabox-backend/internal/radio"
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

	clients, err := apikey.Parse(os.Getenv("API_CLIENTS"))
	if err != nil {
		return fmt.Errorf("API_CLIENTS: %w. To create a key, run 'make key'", err)
	}

	stations, err := radio.NewSampleStore()
	if err != nil {
		return fmt.Errorf("reading the saved stations: %w", err)
	}

	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(ctx, "tcp", addr)
	if err != nil {
		return err
	}

	return httpserver.Run(ctx, logger, listener, routes(clients, radio.NewHandler(logger, stations)))
}

// openPaths need no API key. Every other path does.
var openPaths = []string{"/health"}

// routes says which code answers which path.
func routes(clients *apikey.Clients, live *radio.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health.Handle)
	live.Register(mux)
	return clients.Require(openPaths, problem.Mux(mux))
}
