package filters

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/pqan/einvoice/libs/middlewares"
)

// recoverHandler wraps next and turns a panic inside it into a 500 response.
type recoverHandler struct {
	next   http.Handler
	logger *slog.Logger
}

// Recover turns a panic in a handler into a 500 response instead of a dropped connection.
// Put it inside RequestLog so the panicking request still gets an ID and a log line.
func Recover(logger *slog.Logger, next http.Handler) http.Handler {
	return &recoverHandler{next: next, logger: logger}
}

func (h *recoverHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	defer h.handlePanic(w, r)
	h.next.ServeHTTP(w, r)
}

// handlePanic must be the deferred function itself: recover only works when called directly by it.
func (h *recoverHandler) handlePanic(w http.ResponseWriter, r *http.Request) {
	rec := recover()
	if rec == nil {
		return
	}
	// ReverseProxy panics with ErrAbortHandler to abort a broken copy; net/http handles it silently.
	if rec == http.ErrAbortHandler { //nolint:errorlint // rec is any, net/http compares by value
		panic(rec)
	}
	h.logger.ErrorContext(r.Context(), "panic",
		"process_id", middlewares.ProcessIDFor(w, r),
		"panic", rec,
		"stack", string(debug.Stack()),
	)
	// shortcut: if the handler already wrote headers, the 500 header is ignored (net/http logs "superfluous WriteHeader"); add a written-check if that shows up.
	Write(w, r, http.StatusInternalServerError, internalMessage)
}
