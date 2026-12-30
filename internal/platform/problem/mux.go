package problem

import "net/http"

// Mux passes requests on to mux. When no path matches, or not with that method, mux answers in plain text,
// and Mux puts the error in the contract's format.
func Mux(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, pattern := mux.Handler(r); pattern == "" {
			w = &errorWriter{ResponseWriter: w}
		}
		mux.ServeHTTP(w, r)
	})
}

// errorWriter replaces the body of an error, and leaves any other answer as it is.
type errorWriter struct {
	http.ResponseWriter
	replaced bool
}

func (w *errorWriter) WriteHeader(status int) {
	if status < http.StatusBadRequest {
		w.ResponseWriter.WriteHeader(status)
		return
	}
	w.replaced = true
	Write(w.ResponseWriter, status, "")
}

func (w *errorWriter) Write(body []byte) (int, error) {
	if w.replaced {
		return len(body), nil
	}
	return w.ResponseWriter.Write(body)
}
