package middlewares

import (
	"log/slog"
	"net/http"
	"time"
)

// statusRecorder remembers the status and size of a response, which http.ResponseWriter does not expose.
type statusRecorder struct {
	http.ResponseWriter

	status      int
	bytes       int
	wroteHeader bool
}

func (s *statusRecorder) WriteHeader(code int) {
	if !s.wroteHeader {
		s.status = code
		s.wroteHeader = true
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	s.wroteHeader = true
	n, err := s.ResponseWriter.Write(b)
	s.bytes += n
	return n, err
}

// Unwrap lets http.ResponseController (used by httputil.ReverseProxy to flush) reach the real writer.
func (s *statusRecorder) Unwrap() http.ResponseWriter {
	return s.ResponseWriter
}

// requestLogHandler wraps next and logs one line after each request.
type requestLogHandler struct {
	next   http.Handler
	logger *slog.Logger
}

// RequestLog writes one line per request after it finished: method, path, status, bytes, duration, process ID.
// It never logs the body or the query string.
func RequestLog(logger *slog.Logger, next http.Handler) http.Handler {
	return &requestLogHandler{next: next, logger: logger}
}

func (h *requestLogHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
	h.next.ServeHTTP(rec, r)

	level := slog.LevelInfo
	switch {
	case rec.status >= http.StatusInternalServerError:
		level = slog.LevelError
	case rec.status >= http.StatusBadRequest:
		level = slog.LevelWarn
	}
	h.logger.Log(r.Context(), level, "http request",
		"process_id", ProcessIDFor(rec, r),
		"method", r.Method,
		"path", r.URL.Path,
		"status", rec.status,
		"bytes", rec.bytes,
		"duration", time.Since(start),
	)
}
