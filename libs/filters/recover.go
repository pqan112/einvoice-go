package filters

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/middlewares"
)

type recoverer struct {
	logger *slog.Logger
}

// Recover turns a panic in a handler into a 500 response instead of a dropped connection.
// It is our own (not gin.Recovery) because gin.Recovery swallows http.ErrAbortHandler.
// Register it after RequestLog so the panicking request still gets a log line with status 500.
func Recover(logger *slog.Logger) gin.HandlerFunc {
	rc := recoverer{logger: logger}
	// rc.handle without () is a method value: a function that remembers rc, so Gin can call it later.
	return rc.handle
}

func (rc recoverer) handle(c *gin.Context) {
	// defer runs handlePanic when handle ends, also when a handler below it panicked.
	defer rc.handlePanic(c)
	c.Next()
}

// handlePanic must be the deferred function itself: recover only works when called directly by it.
func (rc recoverer) handlePanic(c *gin.Context) {
	rec := recover()
	if rec == nil {
		return
	}
	// ReverseProxy panics with ErrAbortHandler to abort a broken copy; net/http handles it silently.
	if rec == http.ErrAbortHandler { //nolint:errorlint // rec is any, net/http compares by value
		panic(rec)
	}
	rc.logger.ErrorContext(c.Request.Context(), "panic",
		"process_id", middlewares.ProcessIDFrom(c.Request.Context()),
		"panic", rec,
		"stack", string(debug.Stack()),
	)
	// Headers already sent: a second WriteHeader would only log "superfluous WriteHeader".
	if c.Writer.Written() {
		return
	}
	Write(c.Writer, c.Request, http.StatusInternalServerError, internalMessage)
}
