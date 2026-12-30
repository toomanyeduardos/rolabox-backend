package health_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/toomanyeduardos/rolabox-backend/internal/platform/health"
)

func TestHandle(t *testing.T) {
	response := httptest.NewRecorder()

	health.Handle(response, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/health", nil))

	if response.Code != http.StatusOK {
		t.Errorf("code = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}

	var body struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("body isn't JSON: %v", err)
	}
	if body.Status != "ok" {
		t.Errorf("status = %q, want ok", body.Status)
	}
}
