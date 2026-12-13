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
	gin.SetMode(cfg.GinMode())
	engine := gin.New()
	// Order matters: ProcessID first, RequestLog next (sees the ID), Recover innermost so a panic still gets a logged 500.
	engine.Use(middlewares.ProcessID(), middlewares.RequestLog(logger), filters.Recover(logger))
	health.Register(engine)
	if cfg.DocsEnabled {
		openapi.Register(engine, "", "eInvoice invoice API", docsmodule.Spec)
	}

	invoicemodule.Register(engine)

	return engine
}
