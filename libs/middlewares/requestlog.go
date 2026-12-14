package middlewares

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

// RequestLog writes one line per request after it finished: method, path, status, bytes, duration, process ID.
// It never logs the body or the query string. Register it after ProcessID so the ID is already set.
func RequestLog() gin.HandlerFunc {
	return requestLog
}

func requestLog(c *gin.Context) {
	start := time.Now()
	c.Next()

	status := c.Writer.Status()
	level := slog.LevelInfo
	switch {
	case status >= 500:
		level = slog.LevelError
	case status >= 400:
		level = slog.LevelWarn
	}

	// Size is -1 when the handler wrote nothing.
	bytes := max(c.Writer.Size(), 0)

	slog.Log(c.Request.Context(), level, "http request",
		"process_id", ProcessIDFrom(c.Request.Context()),
		"method", c.Request.Method,
		"path", c.Request.URL.Path,
		"status", status,
		"bytes", bytes,
		"duration", time.Since(start),
	)
}
