// Package health serves the liveness, readiness and startup probes every service exposes.
package health

import (
	"net/http"
	"runtime"

	"github.com/pqan/einvoice/libs/dto"
)

// Register adds GET /health/liveness, /health/readiness and /health/startup to mux.
func Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /health/liveness", livenessHandler)
	mux.HandleFunc("GET /health/readiness", readinessHandler)
	mux.HandleFunc("GET /health/startup", startupHandler)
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

func writeHealth(w http.ResponseWriter, res healthResponse) {
	code := http.StatusOK
	if res.Status != "ok" {
		code = http.StatusServiceUnavailable
	}
	dto.Write(w, code, res)
}

// livenessHandler: is the process alive and not leaking memory?
func livenessHandler(w http.ResponseWriter, _ *http.Request) {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	heap := indicator{Status: "up"}
	if mem.HeapAlloc > maxHeapBytes {
		heap.Status = "down"
	}
	checks := map[string]indicator{"memory_heap": heap}
	writeHealth(w, newHealthResponse(checks))
}

// readinessHandler: can the service take traffic? No dependencies yet;
// later commits add Mongo, Postgres, Redis and Kafka pings here.
func readinessHandler(w http.ResponseWriter, _ *http.Request) {
	checks := map[string]indicator{}
	writeHealth(w, newHealthResponse(checks))
}

// startupHandler: has the service finished booting?
func startupHandler(w http.ResponseWriter, _ *http.Request) {
	dto.Write(w, http.StatusOK, map[string]string{"status": "ok"})
}
