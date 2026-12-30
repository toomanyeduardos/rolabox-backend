package problem_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/toomanyeduardos/rolabox-backend/internal/platform/problem"
)

func TestWrite(t *testing.T) {
	tests := []struct {
		name   string
		status int
		detail string
		want   string
	}{
		{"with a detail", http.StatusNotFound, "there is no region US-ZZ", `{"title":"Not Found","status":404,"detail":"there is no region US-ZZ"}`},
		{"without one", http.StatusInternalServerError, "", `{"title":"Internal Server Error","status":500}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := httptest.NewRecorder()

			problem.Write(response, tt.status, tt.detail)

			if response.Code != tt.status {
				t.Errorf("code = %d, want %d", response.Code, tt.status)
			}
			if got := response.Header().Get("Content-Type"); got != "application/problem+json" {
				t.Errorf("Content-Type = %q", got)
			}
			if got := response.Body.String(); got != tt.want+"\n" {
				t.Errorf("body = %s, want %s", got, tt.want)
			}
		})
	}
}
