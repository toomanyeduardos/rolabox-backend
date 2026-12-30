package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRoutes(t *testing.T) {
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
			request := httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, nil)
			response := httptest.NewRecorder()

			routes().ServeHTTP(response, request)

			if response.Code != tt.want {
				t.Errorf("%s %s = %d, want %d", tt.method, tt.path, response.Code, tt.want)
			}
		})
	}
}
