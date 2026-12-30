package radio

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// fakeStore has a made-up country with no regions, and one removed station. When err is set, every
// method fails with it.
type fakeStore struct{ err error }

func (f fakeStore) Places(context.Context) ([]Place, error) {
	return []Place{{Code: "XX", Name: "Example Country"}}, f.err
}

func (f fakeStore) Stations(context.Context, string, string) (StationList, error) {
	return StationList{
		UpdatedAt: time.Date(2027, 1, 1, 6, 0, 0, 0, time.UTC),
		Stations:  []Station{{ID: "st_1", Name: "Radio Uno", StreamURL: "https://a.example/?a=1&b=2"}},
	}, f.err
}

func (f fakeStore) Removed(context.Context) (RemovedList, error) {
	return RemovedList{
		UpdatedAt: time.Date(2027, 1, 1, 6, 0, 0, 0, time.UTC),
		Stations:  []RemovedStation{{ID: "st_2", RemovedBy: "rolabox", RemovedAt: time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)}},
	}, f.err
}

func get(t *testing.T, store store, logs *bytes.Buffer, path, etag string) *httptest.ResponseRecorder {
	t.Helper()

	mux := http.NewServeMux()
	NewHandler(slog.New(slog.NewJSONHandler(logs, nil)), store).Register(mux)

	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	if etag != "" {
		request.Header.Set("If-None-Match", etag)
	}
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	return response
}

func TestAnswers(t *testing.T) {
	tests := []struct {
		name string
		path string
		code int
		want string
	}{
		{"places with no regions", "/v1/radio/places", 200, `{"countries":[{"code":"XX","name":"Example Country","regions":[]}]}`},
		{
			"stations with no region, codec or bitrate", "/v1/radio/stations?country=XX", 200,
			`{"country":"XX","updatedAt":"2027-01-01T06:00:00Z","stations":[{"id":"st_1","name":"Radio Uno","streamUrl":"https://a.example/?a=1&b=2"}]}`,
		},
		{"a region where there are none", "/v1/radio/stations?country=XX&region=XX-A", 404, `{"title":"Not Found","status":404,"detail":"there is no region with that code in this country"}`},
		{
			"removed stations", "/v1/radio/removed", 200,
			`{"updatedAt":"2027-01-01T06:00:00Z","stations":[{"id":"st_2","removedBy":"rolabox","removedAt":"2026-12-28"}]}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := get(t, fakeStore{}, &bytes.Buffer{}, tt.path, "")

			if got := strings.TrimSpace(response.Body.String()); response.Code != tt.code || got != tt.want {
				t.Errorf("got  %d %s\nwant %d %s", response.Code, got, tt.code, tt.want)
			}
		})
	}
}

func TestSavedCopies(t *testing.T) {
	const path = "/v1/radio/removed"
	first := get(t, fakeStore{}, &bytes.Buffer{}, path, "")
	etag := first.Header().Get("ETag")
	if first.Code != http.StatusOK || etag == "" || first.Header().Get("Cache-Control") != cacheControl {
		t.Fatalf("first answer = %d, with the headers %v", first.Code, first.Header())
	}

	tests := []struct {
		name string
		etag string
		want int
	}{
		{"the current one", etag, http.StatusNotModified},
		{"compressed by a proxy", "W/" + etag, http.StatusNotModified},
		{"one of several", `"old", ` + etag, http.StatusNotModified},
		{"an old one", `"old"`, http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := get(t, fakeStore{}, &bytes.Buffer{}, path, tt.etag)

			if response.Code != tt.want {
				t.Fatalf("code = %d, want %d", response.Code, tt.want)
			}
			if response.Header().Get("ETag") != etag || response.Header().Get("Cache-Control") != cacheControl {
				t.Errorf("headers = %v, want the same ETag and Cache-Control", response.Header())
			}
			if tt.want == http.StatusNotModified && response.Body.Len() > 0 {
				t.Errorf("a 304 has the body %q", response.Body)
			}
		})
	}
}

func TestStoreFailureIsLoggedAndNotShown(t *testing.T) {
	broken := fakeStore{err: errors.New("the database is on fire")}

	for _, path := range []string{"/v1/radio/places", "/v1/radio/stations?country=XX", "/v1/radio/removed"} {
		var logs bytes.Buffer
		response := get(t, broken, &logs, path, "")

		if response.Code != http.StatusInternalServerError || strings.Contains(response.Body.String(), "fire") {
			t.Errorf("%s = %d %s, want a 500 without the reason", path, response.Code, response.Body)
		}
		if !strings.Contains(logs.String(), "the database is on fire") {
			t.Errorf("%s: the reason isn't in the log", path)
		}
	}
}
