package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

type errBody struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json") // headers first...
	w.WriteHeader(status)                              // ...then the status
	if err := json.NewEncoder(w).Encode(v); err != nil {
		// The status is already sent, so all we can do is log.
		log.Printf("write json: %v", err)
	}
}

func writeErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		writeJSON(w, http.StatusNotFound, errBody{"not found"})
	case errors.Is(err, ErrInvalid):
		writeJSON(w, http.StatusBadRequest, errBody{err.Error()})
	default:
		// Log the real error, but don't leak internals to the client.
		log.Printf("internal error: %v", err)
		writeJSON(w, http.StatusInternalServerError, errBody{"internal error"})
	}
}
