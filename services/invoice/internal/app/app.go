// Package app wires the invoice service: modules first, then the shared middleware (like NestJS app.module.ts).
package app

import (
	"log/slog"
	"net/http"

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

	// Wrap from the inside out: mux, Recover, RequestLog, ProcessID.
	// ProcessID ends up outermost, so it runs first and the log line already sees the ID.
	// Recover sits inside RequestLog, so a panic becomes a 500 that is still logged.
	handler := filters.Recover(logger)(mux)
	handler = middlewares.RequestLog(logger)(handler)
	return middlewares.ProcessID(handler)
}
