// Package utils holds small shared helpers for HTTP JSON and password hashing.
package utils

import (
	"encoding/json"
	"net/http"
)

// ErrorResponse is the standard JSON shape for API errors.
type ErrorResponse struct {
	Error string `json:"error"`
}

// WriteJSON sets Content-Type, writes status, and encodes data as JSON.
func WriteJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// WriteError responds with a JSON error message and HTTP status code.
func WriteError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, ErrorResponse{Error: message})
}
