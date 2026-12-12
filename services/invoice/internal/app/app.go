// Package app wires the invoice service: modules first, then the shared middleware (like NestJS app.module.ts).
package app

import (
	"log/slog"
	"net/http"

	"github.com/pqan/einvoice/libs/health"
	"github.com/pqan/einvoice/libs/middlewares"
	"github.com/pqan/einvoice/libs/openapi"
	"github.com/pqan/einvoice/services/invoice/internal/app/modules/docs"
	"github.com/pqan/einvoice/services/invoice/internal/config"
)

// New returns the handler of the whole service.
func New(cfg config.Config, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	health.Register(mux)
	if cfg.DocsEnabled {
		openapi.Register(mux, "", "eInvoice invoice API", docs.Spec)
	}

	// Wrap from the inside out: mux first, then RequestLog, then ProcessID.
	// ProcessID ends up outermost, so it runs first and the log line already sees the ID.
	handler := middlewares.RequestLog(logger)(mux)
	return middlewares.ProcessID(handler)
}
