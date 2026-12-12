package filters

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/pqan/einvoice/libs/middlewares"
)

// Recover turns a panic in a handler into a 500 response instead of a dropped connection.
// Put it inside RequestLog so the panicking request still gets an ID and a log line.
func Recover(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				rec := recover()
				if rec == nil {
					return
				}
				// ReverseProxy panics with ErrAbortHandler to abort a broken copy; net/http handles it silently.
				if rec == http.ErrAbortHandler { //nolint:errorlint // rec is any, net/http compares by value
					panic(rec)
				}
				logger.ErrorContext(r.Context(), "panic",
					"process_id", middlewares.ProcessIDFrom(r.Context()),
					"panic", rec,
					"stack", string(debug.Stack()),
				)
				// shortcut: if the handler already wrote headers, the 500 header is ignored (net/http logs "superfluous WriteHeader"); add a written-check if that shows up.
				Write(w, r, http.StatusInternalServerError, internalMessage)
			}()
			next.ServeHTTP(w, r)
		})
	}
}
