// Package filters turns errors and panics into the error response (NestJS AllExceptionFilter).
package filters

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/apperr"
	"github.com/pqan/einvoice/libs/dto"
	"github.com/pqan/einvoice/libs/middlewares"
)

const internalMessage = "internal server error"

// Write sends the error envelope {message, statusCode, processId} with the given status.
func Write(w http.ResponseWriter, r *http.Request, status int, message string) {
	dto.Write(w, status, dto.Response[any]{
		Message:    message,
		StatusCode: status,
		ProcessID:  middlewares.ProcessIDFrom(r.Context()),
	})
}

// WriteError maps err to a status and writes it. Only mapped (4xx) errors show their text;
// anything else is a 500 with a generic message, and the cause goes to the log only.
func WriteError(c *gin.Context, logger *slog.Logger, err error) {
	ctx := c.Request.Context()
	status := statusOf(err)
	if status == http.StatusInternalServerError {
		logger.ErrorContext(
			ctx, "unhandled error",
			"process_id", middlewares.ProcessIDFrom(ctx),
			"error", err,
		)
		Write(c.Writer, c.Request, status, internalMessage)
		return
	}
	Write(c.Writer, c.Request, status, err.Error())
}

func statusOf(err error) int {
	switch {
	case errors.Is(err, apperr.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, apperr.ErrConflict):
		return http.StatusConflict
	case errors.Is(err, apperr.ErrInvalid):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}
