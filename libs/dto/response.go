package dto

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/middlewares"
)

// Response is the envelope every successful API response uses (NestJS ResponseDto).
type Response[T any] struct {
	Message    string `json:"message"`
	StatusCode int    `json:"statusCode"`
	ProcessID  string `json:"processId,omitempty"`
	Data       T      `json:"data,omitempty"`
}

// Write encodes body as JSON with the given status, without the envelope.
// The header must be set before WriteHeader, so keep both here.
func Write(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// WriteJSON wraps data in a Response and writes it with the given status.
func WriteJSON[T any](c *gin.Context, status int, data T) {
	Write(c.Writer, status, Response[T]{
		Message:    http.StatusText(status),
		StatusCode: status,
		ProcessID:  middlewares.ProcessIDFrom(c.Request.Context()),
		Data:       data,
	})
}
