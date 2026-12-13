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
	engine.Use(middlewares.ProcessID())
	health.Register(engine)
	if cfg.DocsEnabled {
		openapi.Register(engine, "", "eInvoice invoice API", docsmodule.Spec)
	}

	invoicemodule.Register(engine)

	// ProcessID runs inside the engine (engine.Use). Recover and RequestLog still wrap it until 18f/18g.
	// Recover sits inside RequestLog, so a panic becomes a 500 that is still logged.
	var handler http.Handler = engine
	handler = filters.Recover(logger, handler)
	handler = middlewares.RequestLog(logger, handler)
	return handler
}
