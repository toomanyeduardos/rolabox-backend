package radio

import (
	"strings"
	"testing"
)

func TestReadDirectoryRefusesWhatIsNotAList(t *testing.T) {
	for _, text := range []string{"", "<html>", `[{"name":"cut off`} {
		if _, err := ReadDirectory(strings.NewReader(text)); err == nil {
			t.Errorf("reading %q gave no error", text)
		}
	}
}

func TestStreamURL(t *testing.T) {
	tests := []struct {
		name     string
		listed   string
		resolved string
		want     string
	}{
		{"a stream", "https://a.example/live", "https://edge7.a.example/live", "https://a.example/live"},
		{"a playlist", "https://a.example/live.pls?x=1", "https://a.example/live", "https://a.example/live"},
		{"a playlist not read yet", "https://a.example/live.m3u", "", "https://a.example/live.m3u"},
		{"an HLS stream", "https://a.example/live.m3u8", "https://b.example/live", "https://a.example/live.m3u8"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := (DirectoryStation{URL: tt.listed, ResolvedURL: tt.resolved}).streamURL(); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
