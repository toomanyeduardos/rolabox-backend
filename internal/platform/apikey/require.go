package apikey

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"

	"github.com/toomanyeduardos/rolabox-backend/internal/platform/httpserver"
	"github.com/toomanyeduardos/rolabox-backend/internal/platform/problem"
)

// Header carries the key. A key is never read from the URL, because URLs end up in logs.
const Header = "X-Api-Key"

// Require passes on only the requests with a client's key, and within its limit. The open paths need no
// key. Any other path does, even one that doesn't exist, so a new one can't be left open by mistake.
func (c *Clients) Require(open []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if slices.Contains(open, r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}

		found, exists := c.byHash[hashOf(r.Header.Get(Header))]
		if exists {
			httpserver.LogClient(r.Context(), found.name)
		}
		if !exists || found.off {
			// The same answer for every reason, so that it says nothing about which keys exist.
			problem.Write(w, http.StatusUnauthorized, "a valid "+Header+" header is required")
			return
		}

		if allowed, wait := found.limit.take(); !allowed {
			w.Header().Set("Retry-After", strconv.Itoa(wait))
			problem.Write(w, http.StatusTooManyRequests, fmt.Sprintf("try again in %d seconds", wait))
			return
		}
		next.ServeHTTP(w, r)
	})
}
