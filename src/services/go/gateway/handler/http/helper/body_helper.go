package helper

import (
	"bytes"
	"errors"
	"io"
	"net/http"
)

// LimitBody refuses a request whose body is over max bytes, before anything is
// forwarded. The body is read whole: the JSON decoder stops after the first
// value, so a limit on the reader alone would let the rest through unnoticed.
func LimitBody(next http.Handler, max int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, max))
		var tooLarge *http.MaxBytesError
		switch {
		case errors.As(err, &tooLarge):
			refuse(w, http.StatusRequestEntityTooLarge)
			return
		case err != nil:
			refuse(w, http.StatusBadRequest)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		r.ContentLength = int64(len(body))
		next.ServeHTTP(w, r)
	})
}

// refuse answers with a message field, as the gateway's other errors have.
func refuse(w http.ResponseWriter, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, _ = io.WriteString(w, `{"message":"`+http.StatusText(code)+`"}`)
}
