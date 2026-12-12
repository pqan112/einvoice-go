package httpx

import (
	"encoding/json"
	"net/http"
)

// Response is the envelope every successful API response uses (NestJS ResponseDto).
type Response[T any] struct {
	Message    string `json:"message"`
	StatusCode int    `json:"statusCode"`
	ProcessID  string `json:"processId,omitempty"`
	Data       T      `json:"data,omitempty"`
}

// WriteJSON wraps data in a Response and writes it with the given status.
func WriteJSON[T any](w http.ResponseWriter, r *http.Request, status int, data T) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Response[T]{
		Message:    http.StatusText(status),
		StatusCode: status,
		ProcessID:  ProcessIDFrom(r.Context()),
		Data:       data,
	})
}
