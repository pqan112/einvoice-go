// Package filters turns errors and panics into the error response (NestJS AllExceptionFilter).
package filters

import (
	"errors"
	"log/slog"
	"net/http"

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
func WriteError(w http.ResponseWriter, r *http.Request, logger *slog.Logger, err error) {
	status := statusOf(err)
	if status == http.StatusInternalServerError {
		logger.ErrorContext(r.Context(), "unhandled error",
			"process_id", middlewares.ProcessIDFrom(r.Context()),
			"error", err,
		)
		Write(w, r, status, internalMessage)
		return
	}
	Write(w, r, status, err.Error())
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
