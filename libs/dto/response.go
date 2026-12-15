package dto

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/middlewares"
)

// Response is the envelope every successful API response uses (NestJS ResponseDto).
// [T any] is a generic type parameter: Response[Invoice] is the same struct with Data typed as Invoice.
type Response[T any] struct {
	Message    string `json:"message"`
	StatusCode int    `json:"statusCode"`
	ProcessID  string `json:"processId,omitempty"`
	// No omitempty: it would drop zero values (0, false, "", empty slice) of T.
	Data T `json:"data"`
}

// Output is what a huma handler returns: huma writes Body as the JSON response.
type Output[T any] struct {
	Body Response[T]
}

// NewResponse builds the envelope; the processId comes from ctx (set by the ProcessID middleware).
func NewResponse[T any](ctx context.Context, status int, data T) Response[T] {
	return Response[T]{
		Message:    http.StatusText(status),
		StatusCode: status,
		ProcessID:  middlewares.ProcessIDFrom(ctx),
		Data:       data,
	}
}

// Write encodes body as JSON with the given status, without the envelope.
// The header must be set before WriteHeader, so keep both here.
func Write(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// WriteJSON wraps data in a Response and writes it with the given status.
// Go infers T from data, so callers write dto.WriteJSON(c, status, inv) without naming the type.
func WriteJSON[T any](c *gin.Context, status int, data T) {
	Write(c.Writer, status, NewResponse(c.Request.Context(), status, data))
}
