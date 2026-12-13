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
	docsmodule "github.com/pqan/einvoice/services/invoice/internal/app/modules/docs"
	invoicemodule "github.com/pqan/einvoice/services/invoice/internal/app/modules/invoice"
	"github.com/pqan/einvoice/services/invoice/internal/config"
)

// New returns the handler of the whole service.
func New(cfg config.Config, logger *slog.Logger) http.Handler {
	engine := gin.New()
	health.Register(engine)
	if cfg.DocsEnabled {
		openapi.Register(engine, "", "eInvoice invoice API", docsmodule.Spec)
	}

	invoicemodule.Register(engine)

	// Gin owns every route now; the middleware below still wraps the engine until 18e-18g move it into Gin.
	// Wrap from the inside out: engine, Recover, RequestLog, ProcessID.
	// ProcessID ends up outermost, so it runs first and the log line already sees the ID.
	// Recover sits inside RequestLog, so a panic becomes a 500 that is still logged.
	handler := filters.Recover(logger)(engine)
	handler = middlewares.RequestLog(logger)(handler)
	return middlewares.ProcessID(handler)
}
