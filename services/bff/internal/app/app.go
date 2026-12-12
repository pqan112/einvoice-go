// Package app wires the bff service: modules first, then the shared middleware (like NestJS app.module.ts).
package app

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/filters"
	"github.com/pqan/einvoice/libs/health"
	"github.com/pqan/einvoice/libs/httpclient"
	"github.com/pqan/einvoice/libs/invoiceapi"
	"github.com/pqan/einvoice/libs/middlewares"
	"github.com/pqan/einvoice/libs/openapi"
	"github.com/pqan/einvoice/services/bff/internal/app/modules/docs"
	"github.com/pqan/einvoice/services/bff/internal/app/modules/invoice"
	"github.com/pqan/einvoice/services/bff/internal/config"
)

// APIPrefix is the public prefix; bff strips it before forwarding.
const APIPrefix = "/api"

// New returns the handler of the whole service.
func New(cfg config.Config, logger *slog.Logger) http.Handler {
	client := httpclient.New(cfg.HTTPClient, logger)
	invoiceProxy := invoice.New(cfg.InvoiceURL, client.Transport, logger)

	engine := gin.New()
	health.Register(engine)

	mux := http.NewServeMux()
	if cfg.DocsEnabled {
		// The browser only reaches bff (in Docker invoice is private, and a call to another port needs CORS),
		// so bff forwards the invoice spec: /api/docs/invoice/openapi.yaml reaches invoice as /openapi.yaml.
		invoiceDocs := APIPrefix + "/docs/invoice"
		invoiceLink := openapi.Link{Name: "eInvoice invoice API", URL: invoiceDocs + "/openapi.yaml"}
		openapi.Register(engine, APIPrefix, "eInvoice bff API", docs.Spec, invoiceLink)
		mux.Handle("GET "+invoiceDocs+"/openapi.yaml", http.StripPrefix(invoiceDocs, invoiceProxy))
	}

	invoiceClient := invoiceapi.New(cfg.InvoiceURL, client)
	// The method pattern is more specific than the "/api/invoices/" prefix below, so GET by id wins over the proxy.
	mux.Handle("GET "+APIPrefix+"/invoices/{id}", invoice.GetInvoice(invoiceClient, logger))

	// /api/invoices and /api/invoices/... reach invoice as /invoices and /invoices/...
	mux.Handle(APIPrefix+"/invoices", http.StripPrefix(APIPrefix, invoiceProxy))
	mux.Handle(APIPrefix+"/invoices/", http.StripPrefix(APIPrefix, invoiceProxy))

	// Gin owns health and docs; every other route still lives in the mux and is reached through NoRoute.
	// Later commits move the remaining routes and middleware from the mux to Gin one by one.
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
