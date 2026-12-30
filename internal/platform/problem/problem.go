// Package problem writes errors in the format of the API contract, which is the one of RFC 9457.
package problem

import (
	"encoding/json"
	"net/http"
)

// Write answers with an error. The detail is for a developer to read, and can be empty. It must not
// contain a key, or anything internal such as another error's text.
func Write(w http.ResponseWriter, status int, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)

	// Writing fails only when the client has gone, and then there is nobody to tell.
	_ = json.NewEncoder(w).Encode(struct {
		Title  string `json:"title"`
		Status int    `json:"status"`
		Detail string `json:"detail,omitempty"`
	}{http.StatusText(status), status, detail})
}
