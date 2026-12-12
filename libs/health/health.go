// Package health serves the liveness, readiness and startup probes every service exposes.
package health

import (
	"net/http"
	"runtime"

	"github.com/gin-gonic/gin"
)

// Register adds GET /health/liveness, /health/readiness and /health/startup to r.
func Register(r gin.IRoutes) {
	r.GET("/health/liveness", livenessHandler)
	r.GET("/health/readiness", readinessHandler)
	r.GET("/health/startup", startupHandler)
}

// maxHeapBytes mirrors the NestJS liveness check: memory_heap limit 150 MB.
const maxHeapBytes = 150 * 1024 * 1024

// indicator is one health check result, shaped like @nestjs/terminus.
type indicator struct {
	Status string `json:"status"`
}

// healthResponse is the terminus response shape.
type healthResponse struct {
	Status  string               `json:"status"`
	Info    map[string]indicator `json:"info"`
	Error   map[string]indicator `json:"error"`
	Details map[string]indicator `json:"details"`
}

// newHealthResponse sorts checks into info (up) and error (down).
func newHealthResponse(checks map[string]indicator) healthResponse {
	res := healthResponse{
		Status:  "ok",
		Info:    map[string]indicator{},
		Error:   map[string]indicator{},
		Details: checks,
	}
	for name, check := range checks {
		if check.Status == "up" {
			res.Info[name] = check
		} else {
			res.Error[name] = check
			res.Status = "error"
		}
	}
	return res
}

func writeHealth(c *gin.Context, res healthResponse) {
	code := http.StatusOK
	if res.Status != "ok" {
		code = http.StatusServiceUnavailable
	}
	c.JSON(code, res)
}

// livenessHandler: is the process alive and not leaking memory?
func livenessHandler(c *gin.Context) {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	heap := indicator{Status: "up"}
	if mem.HeapAlloc > maxHeapBytes {
		heap.Status = "down"
	}
	checks := map[string]indicator{"memory_heap": heap}
	writeHealth(c, newHealthResponse(checks))
}

// readinessHandler: can the service take traffic? No dependencies yet;
// later commits add Mongo, Postgres, Redis and Kafka pings here.
func readinessHandler(c *gin.Context) {
	checks := map[string]indicator{}
	writeHealth(c, newHealthResponse(checks))
}

// startupHandler: has the service finished booting?
func startupHandler(c *gin.Context) {
	c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}
