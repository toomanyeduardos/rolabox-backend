package apikey_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/toomanyeduardos/rolabox-backend/internal/platform/apikey"
)

// Every key in these tests is created when they run, so that none is in the repo.

func parse(t *testing.T, settings ...apikey.Setting) *apikey.Clients {
	t.Helper()

	text, err := json.Marshal(settings)
	if err != nil {
		t.Fatal(err)
	}
	clients, err := apikey.Parse(string(text))
	if err != nil {
		t.Fatal(err)
	}
	return clients
}

// protect returns a handler that needs a key for every path but /open.
func protect(clients *apikey.Clients) http.Handler {
	return clients.Require([]string{"/open"}, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
}

func ask(t *testing.T, handler http.Handler, path, key string) *httptest.ResponseRecorder {
	t.Helper()

	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	if key != "" {
		request.Header.Set(apikey.Header, key)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func TestRequireChecksTheKey(t *testing.T) {
	oldKey, oldHash := apikey.New()
	newKey, newHash := apikey.New()
	offKey, offHash := apikey.New()
	unknownKey, _ := apikey.New()

	handler := protect(parse(t,
		apikey.Setting{Name: "app", KeyHashes: []string{oldHash, newHash}, RequestsPerMinute: 100},
		apikey.Setting{Name: "former-app", KeyHashes: []string{offHash}, RequestsPerMinute: 100, Off: true},
	))

	tests := []struct {
		name string
		path string
		key  string
		want int
	}{
		{"the client's first key", "/v1/thing", oldKey, http.StatusOK},
		{"the client's second key", "/v1/thing", newKey, http.StatusOK},
		{"no key", "/v1/thing", "", http.StatusUnauthorized},
		{"an unknown key", "/v1/thing", unknownKey, http.StatusUnauthorized},
		{"a switched-off client", "/v1/thing", offKey, http.StatusUnauthorized},
		{"a hash instead of its key", "/v1/thing", oldHash, http.StatusUnauthorized},
		{"a key in the URL", "/v1/thing?X-Api-Key=" + oldKey, "", http.StatusUnauthorized},
		{"an open path", "/open", "", http.StatusOK},
		{"a path under an open one", "/open/more", "", http.StatusUnauthorized},
	}

	refusal := ""
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := ask(t, handler, tt.path, tt.key)

			if response.Code != tt.want {
				t.Fatalf("code = %d, want %d", response.Code, tt.want)
			}
			if tt.want != http.StatusUnauthorized {
				return
			}
			if got := response.Header().Get("Content-Type"); got != "application/problem+json" {
				t.Errorf("Content-Type = %q", got)
			}
			if refusal == "" {
				refusal = response.Body.String()
			}
			if got := response.Body.String(); got != refusal {
				t.Errorf("body = %s, want the same for every reason: %s", got, refusal)
			}
		})
	}
}

func TestRequireLimitsRequests(t *testing.T) {
	// Inside synctest, time is simulated: a sleep ends at once, and the clock moves forward.
	synctest.Test(t, func(t *testing.T) {
		firstKey, firstHash := apikey.New()
		secondKey, secondHash := apikey.New()
		otherKey, otherHash := apikey.New()
		handler := protect(parse(t,
			apikey.Setting{Name: "app", KeyHashes: []string{firstHash, secondHash}, RequestsPerMinute: 2},
			apikey.Setting{Name: "other-app", KeyHashes: []string{otherHash}, RequestsPerMinute: 2},
		))
		expect := func(what, key string, want int) *httptest.ResponseRecorder {
			t.Helper()
			response := ask(t, handler, "/v1/thing", key)
			if response.Code != want {
				t.Fatalf("%s: code = %d, want %d", what, response.Code, want)
			}
			return response
		}

		expect("first request", firstKey, http.StatusOK)
		expect("second request, with the other key", secondKey, http.StatusOK)

		refused := expect("over the limit", firstKey, http.StatusTooManyRequests)
		if got := refused.Header().Get("Retry-After"); got != "30" {
			t.Errorf("Retry-After = %q, want 30", got)
		}
		expect("over the limit, with the other key", secondKey, http.StatusTooManyRequests)
		expect("another client", otherKey, http.StatusOK)

		time.Sleep(29 * time.Second)
		expect("too early", firstKey, http.StatusTooManyRequests)
		time.Sleep(time.Second)
		expect("after waiting as told", firstKey, http.StatusOK)
		expect("only one came back", firstKey, http.StatusTooManyRequests)

		time.Sleep(time.Hour)
		expect("after an hour", firstKey, http.StatusOK)
		expect("after an hour, again", firstKey, http.StatusOK)
		expect("a quiet hour doesn't add up", firstKey, http.StatusTooManyRequests)
	})
}

func TestParseRefusesBadSettings(t *testing.T) {
	key, hash := apikey.New()
	_, second := apikey.New()
	_, third := apikey.New()

	tests := []struct {
		name    string
		setting string
	}{
		{"nothing", ""},
		{"no clients", "[]"},
		{"not JSON", "rolabox"},
		{"more after the list", `[{"name":"app","keyHashes":["` + hash + `"],"requestsPerMinute":1}] []`},
		{"a field with a typo", `[{"name":"app","keyHashes":["` + hash + `"],"requestsPerMinute":1,"of":true}]`},
		{"no name", `[{"keyHashes":["` + hash + `"],"requestsPerMinute":1}]`},
		{"no limit", `[{"name":"app","keyHashes":["` + hash + `"]}]`},
		{"no keys", `[{"name":"app","requestsPerMinute":1}]`},
		{"three keys", `[{"name":"app","keyHashes":["` + hash + `","` + second + `","` + third + `"],"requestsPerMinute":1}]`},
		{"a key instead of its hash", `[{"name":"app","keyHashes":["` + key + `"],"requestsPerMinute":1}]`},
		{"the same name twice", `[{"name":"app","keyHashes":["` + hash + `"],"requestsPerMinute":1},{"name":"app","keyHashes":["` + second + `"],"requestsPerMinute":1}]`},
		{"the same key twice", `[{"name":"app","keyHashes":["` + hash + `"],"requestsPerMinute":1},{"name":"other","keyHashes":["` + hash + `"],"requestsPerMinute":1}]`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := apikey.Parse(tt.setting)

			if err == nil {
				t.Fatal("got no error")
			}
			if strings.Contains(err.Error(), key) || strings.Contains(err.Error(), hash) {
				t.Errorf("the error repeats a key or a hash: %v", err)
			}
		})
	}
}
