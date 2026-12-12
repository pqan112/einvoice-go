// Package app wires the invoice service: modules first, then the shared middleware (like NestJS app.module.ts).
package app

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/filters"
	"github.com/pqan/einvoice/libs/health"
	"github.com/pqan/einvoice/libs/middlewares"
	"github.com/pqan/einvoice/libs/openapi"
	"github.com/pqan/einvoice/services/invoice/internal/app/modules/docs"
	"github.com/pqan/einvoice/services/invoice/internal/app/modules/invoice"
	"github.com/pqan/einvoice/services/invoice/internal/config"
)

// New returns the handler of the whole service.
func New(cfg config.Config, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	health.Register(mux)
	if cfg.DocsEnabled {
		openapi.Register(mux, "", "eInvoice invoice API", docs.Spec)
	}
	invoice.Register(mux)

	// Gin sits in front of the mux: it has no routes yet, so NoRoute hands every request to the mux.
	// Later commits move routes and middleware from the mux to Gin one by one.
	engine := gin.New()
	engine.NoRoute(func(c *gin.Context) {
		// Gin presets the status to 404 for NoRoute; reset it so a mux handler that never calls WriteHeader still replies 200.
		c.Status(http.StatusOK)
		mux.ServeHTTP(c.Writer, c.Request)
	})

	// Wrap from the inside out: engine, Recover, RequestLog, ProcessID.
	// ProcessID ends up outermost, so it runs first and the log line already sees the ID.
	// Recover sits inside RequestLog, so a panic becomes a 500 that is still logged.
	handler := filters.Recover(logger)(engine)
	handler = middlewares.RequestLog(logger)(handler)
	return middlewares.ProcessID(handler)
}
