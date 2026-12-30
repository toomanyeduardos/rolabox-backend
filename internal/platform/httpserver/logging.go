package httpserver

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

// logRequests writes one line for each request. It leaves out headers, addresses and anything after
// the "?", which can identify a person or contain a key.
func logRequests(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		var client string
		next.ServeHTTP(recorder, r.WithContext(context.WithValue(r.Context(), clientKey{}, &client)))

		logger.InfoContext(r.Context(), "request",
			"method", r.Method,
			"path", r.URL.Path,
			"client", client,
			"status", recorder.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

// clientKey finds the client's name among a request's values.
type clientKey struct{}

// LogClient adds the name of the client that sent a request to its line in the log. The line is written
// here, after the request is answered, but only the code that checks the key knows the name.
func LogClient(ctx context.Context, name string) {
	if client, ok := ctx.Value(clientKey{}).(*string); ok {
		*client = name
	}
}

// statusRecorder remembers the status code of a response, which http.ResponseWriter doesn't expose.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// Unwrap lets the standard library reach the original ResponseWriter.
func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}
