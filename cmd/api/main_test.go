package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/toomanyeduardos/rolabox-backend/internal/platform/apikey"
	"github.com/toomanyeduardos/rolabox-backend/internal/radio"
)

// newRoutes returns the API as it is deployed, and the key of a client that can use it.
func newRoutes(t *testing.T, requestsPerMinute int) (http.Handler, string) {
	t.Helper()

	key, hash := apikey.New()
	setting, err := json.Marshal([]apikey.Setting{{Name: "test", KeyHashes: []string{hash}, RequestsPerMinute: requestsPerMinute}})
	if err != nil {
		t.Fatal(err)
	}
	clients, err := apikey.Parse(string(setting))
	if err != nil {
		t.Fatal(err)
	}
	stations, err := radio.NewSampleStore()
	if err != nil {
		t.Fatal(err)
	}
	return routes(clients, radio.NewHandler(slog.New(slog.DiscardHandler), stations)), key
}

func newRequest(t *testing.T, method, path, key string) *http.Request {
	t.Helper()

	request := httptest.NewRequestWithContext(t.Context(), method, path, nil)
	if key != "" {
		request.Header.Set(apikey.Header, key)
	}
	return request
}

func answer(handler http.Handler, request *http.Request) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func TestRoutes(t *testing.T) {
	handler, key := newRoutes(t, 100)
	tests := []struct {
		name   string
		method string
		path   string
		want   int
	}{
		{"health answers", http.MethodGet, "/health", http.StatusOK},
		{"health can only be read", http.MethodPost, "/health", http.StatusMethodNotAllowed},
		{"stations can only be read", http.MethodPost, "/v1/radio/stations", http.StatusMethodNotAllowed},
		{"an unknown path is not found", http.MethodGet, "/nothing-here", http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := answer(handler, newRequest(t, tt.method, tt.path, key)).Code; got != tt.want {
				t.Errorf("%s %s = %d, want %d", tt.method, tt.path, got, tt.want)
			}
		})
	}
}
