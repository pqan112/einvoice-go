package middlewares

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// MaxBodyBytes is the default request body cap (1 MiB); a bigger body gets 413.
const MaxBodyBytes = 1 << 20

// BodyLimit makes reading a request body fail with *http.MaxBytesError once it passes n bytes.
// The error shows up in the bind step; filters maps it to 413.
func BodyLimit(n int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, n)
		c.Next()
	}
}
