package problem_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/toomanyeduardos/rolabox-backend/internal/platform/problem"
)

func TestMux(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /thing", func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "its own error", http.StatusTeapot)
	})
	handler := problem.Mux(mux)

	tests := []struct {
		name     string
		method   string
		path     string
		wantCode int
		wantBody string
	}{
		{"a known path answers by itself", http.MethodGet, "/thing", http.StatusTeapot, "its own error\n"},
		{"an unknown path", http.MethodGet, "/other", http.StatusNotFound, `{"title":"Not Found","status":404}` + "\n"},
		{"another method", http.MethodPost, "/thing", http.StatusMethodNotAllowed, `{"title":"Method Not Allowed","status":405}` + "\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, nil))

			if response.Code != tt.wantCode || response.Body.String() != tt.wantBody {
				t.Errorf("got %d %q, want %d %q", response.Code, response.Body, tt.wantCode, tt.wantBody)
			}
			if tt.wantCode == http.StatusMethodNotAllowed && response.Header().Get("Allow") == "" {
				t.Error("the answer doesn't say which methods are allowed")
			}
		})
	}
}
