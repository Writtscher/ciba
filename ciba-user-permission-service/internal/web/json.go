// Package web holds what the HTTP handlers of the packages share: JSON responses and errors.
package web

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// Error is the body of every error response.
type Error struct {
	Message string `json:"message" example:"userId is required"`
}

// WriteJSON writes body as JSON with the status code.
func WriteJSON(w http.ResponseWriter, r *http.Request, code int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.WarnContext(r.Context(), "response not written", "path", r.URL.Path, "error", err)
	}
}

// WriteError writes an Error with the message and the status code.
func WriteError(w http.ResponseWriter, r *http.Request, code int, message string) {
	WriteJSON(w, r, code, Error{Message: message})
}
