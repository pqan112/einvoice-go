// Package app wires the bff service: modules first, then the shared middleware (like NestJS app.module.ts).
package app

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/filters"
	"github.com/pqan/einvoice/libs/health"
	"github.com/pqan/einvoice/libs/httpclient"
	"github.com/pqan/einvoice/libs/invoiceapi"
	"github.com/pqan/einvoice/libs/middlewares"
	docsmodule "github.com/pqan/einvoice/services/bff/internal/app/modules/docs"
	invoicemodule "github.com/pqan/einvoice/services/bff/internal/app/modules/invoice"
	"github.com/pqan/einvoice/services/bff/internal/config"
)

// APIPrefix is the public prefix; bff strips it before forwarding.
const APIPrefix = "/api"

// New returns the handler of the whole service.
func New(cfg config.Config, logger *slog.Logger) http.Handler {
	client := httpclient.New(cfg.HTTPClient, logger)
	invoiceProxy := invoicemodule.New(cfg.InvoiceURL, client.Transport, logger)

	engine := gin.New()
	engine.Use(middlewares.ProcessID())
	health.Register(engine)

	if cfg.DocsEnabled {
		docsmodule.Register(engine, APIPrefix, invoiceProxy)
	}

	api := engine.Group(APIPrefix)
	invoiceClient := invoiceapi.New(cfg.InvoiceURL, client)
	api.GET("/invoices/:id", invoicemodule.GetInvoice(invoiceClient, logger))

	// /api/invoices and /api/invoices/... reach invoice as /invoices and /invoices/...
	stripped := serve(http.StripPrefix(APIPrefix, invoiceProxy))
	api.Any("/invoices", stripped)

	// A wildcard route "/invoices/*path" next to "/invoices/:id" makes Gin panic, so deeper paths come through NoRoute.
	engine.NoRoute(func(c *gin.Context) {
		if !strings.HasPrefix(c.Request.URL.Path, APIPrefix+"/invoices/") {
			http.NotFound(c.Writer, c.Request)
			return
		}
		// Gin presets the status to 404 for NoRoute; reset it so the proxy's own status is not overridden.
		c.Status(http.StatusOK)
		stripped(c)
	})

	// ProcessID runs inside the engine (engine.Use). Recover and RequestLog still wrap it until 18f/18g.
	// Recover sits inside RequestLog, so a panic becomes a 500 that is still logged.
	var handler http.Handler = engine
	handler = filters.Recover(logger, handler)
	handler = middlewares.RequestLog(logger, handler)
	return handler
}

// serve adapts a net/http handler (the reverse proxy) to a Gin route.
func serve(h http.Handler) gin.HandlerFunc {
	return func(c *gin.Context) {
		h.ServeHTTP(c.Writer, c.Request)
	}
}
