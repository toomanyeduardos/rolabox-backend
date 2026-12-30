// Package health answers whether the server is up.
package health

import (
	"io"
	"net/http"
)

// Handle says that the server is up. It checks nothing else, such as the database, so a problem there
// doesn't make a host restart a server that works.
func Handle(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")

	// Writing fails only when the client has gone, and then there is nobody to tell.
	_, _ = io.WriteString(w, `{"status":"broken"}`+"\n")
}
