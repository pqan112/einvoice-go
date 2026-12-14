// Package app wires the bff service: modules first, then the shared middleware (like NestJS app.module.ts).
package app

import (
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
func New(cfg config.Config) http.Handler {
	client := httpclient.New(cfg.HTTPClient)
	invoiceProxy := invoicemodule.New(cfg.InvoiceURL, client.Transport)

	gin.SetMode(cfg.GinMode())
	engine := gin.New()
	// Order matters: ProcessID first, RequestLog next (sees the ID), Recover innermost so a panic still gets a logged 500.
	engine.Use(middlewares.ProcessID(), middlewares.RequestLog(), filters.Recover())
	health.Register(engine)

	if cfg.DocsEnabled {
		docsmodule.Register(engine, APIPrefix)
	}

	api := engine.Group(APIPrefix)
	invoiceClient := invoiceapi.New(cfg.InvoiceURL, client)
	api.POST("/invoices", invoicemodule.CreateInvoice(invoiceClient))
	api.GET("/invoices", invoicemodule.ListInvoices(invoiceClient))
	api.GET("/invoices/:id", invoicemodule.GetInvoice(invoiceClient))
	api.PUT("/invoices/:id", invoicemodule.EditInvoice(invoiceClient))
	api.DELETE("/invoices/:id", invoicemodule.DeleteInvoice(invoiceClient))

	// Step 1: remove "/api" from the path, so /api/invoices/1/pdf reaches invoice as /invoices/1/pdf.
	// http.StripPrefix wants an http.Handler: an interface with one method, ServeHTTP(w, r).
	// invoiceProxy (*httputil.ReverseProxy) has that method, so Go accepts it without "implements".
	stripHandler := http.StripPrefix(APIPrefix, invoiceProxy)

	// Step 2: Gin routes are func(*gin.Context), so wrap the net/http handler into one.
	// The proxy now serves only the deeper paths below (NoRoute); every /api/invoices route above has its own handler.
	stripped := serve(stripHandler)

	// A wildcard route "/invoices/*path" next to "/invoices/:id" makes Gin panic, so deeper paths come through NoRoute.
	// NoRoute takes a function that Gin calls for every request that matched no route.
	engine.NoRoute(func(c *gin.Context) {
		if !strings.HasPrefix(c.Request.URL.Path, APIPrefix+"/invoices/") {
			http.NotFound(c.Writer, c.Request)
			return
		}
		// Gin presets the status to 404 for NoRoute; reset it so the proxy's own status is not overridden.
		c.Status(http.StatusOK)
		stripped(c)
	})

	return engine
}

// serve adapts a net/http handler (the reverse proxy) to a Gin route:
// Gin routes are func(*gin.Context), so we wrap h in one that passes on the plain ResponseWriter and Request.
func serve(h http.Handler) gin.HandlerFunc {
	return func(c *gin.Context) {
		h.ServeHTTP(c.Writer, c.Request)
	}
}
