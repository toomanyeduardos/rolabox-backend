package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"testing"

	"github.com/toomanyeduardos/rolabox-backend/internal/platform/apikey"
)

// newRoutes returns the API's routes, and the key of a client that can use them.
func newRoutes(t *testing.T) (http.Handler, string) {
	t.Helper()

	key, hash := apikey.New()
	setting, err := json.Marshal([]apikey.Setting{{Name: "test", KeyHashes: []string{hash}, RequestsPerMinute: 100}})
	if err != nil {
		t.Fatal(err)
	}
	clients, err := apikey.Parse(string(setting))
	if err != nil {
		t.Fatal(err)
	}
	return routes(clients), key
}

func ask(t *testing.T, handler http.Handler, method, path, key string) int {
	t.Helper()

	request := httptest.NewRequestWithContext(t.Context(), method, path, nil)
	request.Header.Set(apikey.Header, key)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response.Code
}

func TestRoutes(t *testing.T) {
	handler, key := newRoutes(t)
	tests := []struct {
		name   string
		method string
		path   string
		want   int
	}{
		{"health answers", http.MethodGet, "/health", http.StatusOK},
		{"health can only be read", http.MethodPost, "/health", http.StatusMethodNotAllowed},
		{"an unknown path is not found", http.MethodGet, "/nothing-here", http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ask(t, handler, tt.method, tt.path, key); got != tt.want {
				t.Errorf("%s %s = %d, want %d", tt.method, tt.path, got, tt.want)
			}
		})
	}
}

// contractPath is a path in the OpenAPI file, such as "  /v1/radio/places:".
var contractPath = regexp.MustCompile(`(?m)^  (/\S*):$`)

// Only /health is open. Opening another path is a decision to make here too.
func TestEveryPathButHealthNeedsAKey(t *testing.T) {
	handler, _ := newRoutes(t)

	contract, err := os.ReadFile("../../api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	paths := []string{"/", "/not-in-the-contract"}
	for _, match := range contractPath.FindAllStringSubmatch(string(contract), -1) {
		paths = append(paths, match[1])
	}
	if !slices.Contains(paths, "/health") || !slices.Contains(paths, "/v1/radio/stations") {
		t.Fatalf("the contract's paths weren't read: %q", paths)
	}

	for _, path := range paths {
		want := http.StatusUnauthorized
		if path == "/health" {
			want = http.StatusOK
		}
		if got := ask(t, handler, http.MethodGet, path, ""); got != want {
			t.Errorf("%s without a key = %d, want %d (ADR-002 rule 4)", path, got, want)
		}
	}
}
