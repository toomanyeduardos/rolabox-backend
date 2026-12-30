package httpserver_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/toomanyeduardos/rolabox-backend/internal/platform/httpserver"
)

const testTimeout = 5 * time.Second

func TestRunFinishesRequestsInProgress(t *testing.T) {
	started := make(chan struct{})
	finish := make(chan struct{})
	slow := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		<-finish
		_, _ = io.WriteString(w, "done")
	})

	url, stop, stopped := start(t, io.Discard, slow)

	type result struct {
		body string
		err  error
	}
	answered := make(chan result, 1)
	go func() {
		body, err := get(t.Context(), url)
		answered <- result{body, err}
	}()

	// Ask the server to stop while the request is still being answered.
	wait(t, started, "the request to start")
	stop()

	select {
	case err := <-stopped:
		t.Fatalf("the server stopped before the request finished: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	close(finish)

	if got := wait(t, answered, "the answer"); got.err != nil || got.body != "done" {
		t.Errorf("answer = %q, %v, want done", got.body, got.err)
	}
	if err := wait(t, stopped, "the server to stop"); err != nil {
		t.Errorf("Run returned %v", err)
	}
}

func TestRunLogsRequestsWithoutTheQuery(t *testing.T) {
	var logs bytes.Buffer
	notFound := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpserver.LogClient(r.Context(), "some-app")
		http.NotFound(w, r)
	})

	url, stop, stopped := start(t, &logs, notFound)
	if _, err := get(t.Context(), url+"/some/path?key=secret"); err != nil {
		t.Fatal(err)
	}
	stop()
	if err := wait(t, stopped, "the server to stop"); err != nil {
		t.Fatal(err)
	}

	if strings.Contains(logs.String(), "secret") {
		t.Error("the logs contain the query")
	}
	for line := range strings.Lines(logs.String()) {
		var entry struct {
			Msg    string
			Method string
			Path   string
			Client string
			Status int
		}
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("log line isn't JSON: %s", line)
		}
		if entry.Msg != "request" {
			continue
		}
		if entry.Method != http.MethodGet || entry.Path != "/some/path" || entry.Client != "some-app" || entry.Status != http.StatusNotFound {
			t.Errorf("logged %+v", entry)
		}
		return
	}
	t.Error("the request wasn't logged")
}

// start runs a server on a free port of this computer. It returns the server's URL, a function that
// asks it to stop, and a channel with what Run returned.
func start(t *testing.T, logs io.Writer, handler http.Handler) (string, context.CancelFunc, <-chan error) {
	t.Helper()

	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(t.Context(), "tcp", "localhost:0")
	if err != nil {
		t.Fatal(err)
	}

	ctx, stop := context.WithCancel(t.Context())
	stopped := make(chan error, 1)
	go func() {
		stopped <- httpserver.Run(ctx, slog.New(slog.NewJSONHandler(logs, nil)), listener, handler)
	}()

	return "http://" + listener.Addr().String(), stop, stopped
}

func get(ctx context.Context, url string) (string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return "", err
	}
	defer func() { _ = response.Body.Close() }()

	body, err := io.ReadAll(response.Body)
	return string(body), err
}

// wait returns the next value of a channel, and fails the test if it takes too long.
func wait[T any](t *testing.T, values <-chan T, what string) T {
	t.Helper()

	select {
	case value := <-values:
		return value
	case <-time.After(testTimeout):
		t.Fatalf("waited too long for %s", what)
		panic("unreachable")
	}
}
