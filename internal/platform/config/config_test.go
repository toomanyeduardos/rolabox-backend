package config_test

import (
	"testing"

	"github.com/toomanyeduardos/rolabox-backend/internal/platform/config"
)

func TestAddress(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    string
		wantErr bool
	}{
		{name: "nothing set", want: ":8080"},
		{name: "port set by the host", env: map[string]string{"PORT": "9000"}, want: ":9000"},
		{name: "this computer only", env: map[string]string{"HOST": "localhost"}, want: "localhost:8080"},
		{name: "port is not a number", env: map[string]string{"PORT": "web"}, wantErr: true},
		{name: "port is too high", env: map[string]string{"PORT": "70000"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := config.Address(func(name string) string { return tt.env[name] })

			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, want an error: %t", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("address = %q, want %q", got, tt.want)
			}
		})
	}
}
