// Package httpserver runs a web server with the timeouts, logs and clean shutdown that every role
// needs.
package httpserver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"
)

const (
	// These limit how long a slow or broken client can hold a connection.
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 10 * time.Second
	writeTimeout      = 30 * time.Second
	idleTimeout       = 60 * time.Second

	// Cloud Run stops a program 10 seconds after asking it to stop, so this has to be shorter.
	shutdownTimeout = 8 * time.Second
)

// Run answers requests on listener until ctx ends. Then it stops accepting new ones, waits for those
// in progress, and returns.
func Run(ctx context.Context, logger *slog.Logger, listener net.Listener, handler http.Handler) error {
	server := &http.Server{
		Handler:           logRequests(logger, handler),
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
	}

	// Serve blocks until the server stops, so it runs in a goroutine while this function waits.
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()
	logger.Info("listening", "address", listener.Addr().String())

	select {
	case err := <-served:
		return fmt.Errorf("serving requests: %w", err)
	case <-ctx.Done():
	}

	logger.Info("stopping")

	// ctx has already ended, so the shutdown needs one that hasn't.
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutting down: %w", err)
	}
	if err := <-served; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serving requests: %w", err)
	}

	logger.Info("stopped")
	return nil
}
