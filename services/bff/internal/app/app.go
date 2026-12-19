// Package app wires the bff service: shared middleware, health, docs, the huma routes and the invoice proxy (like NestJS app.module.ts).
package app

import (
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/filters"
	"github.com/pqan/einvoice/libs/health"
	"github.com/pqan/einvoice/libs/httpclient"
	"github.com/pqan/einvoice/libs/invoiceapi"
	"github.com/pqan/einvoice/libs/middlewares"
	"github.com/pqan/einvoice/libs/productapi"
	"github.com/pqan/einvoice/libs/userapi"
	"github.com/pqan/einvoice/services/bff/internal/config"
	docsmodule "github.com/pqan/einvoice/services/bff/internal/modules/docs"
	invoicemodule "github.com/pqan/einvoice/services/bff/internal/modules/invoice"
	productmodule "github.com/pqan/einvoice/services/bff/internal/modules/product"
	usermodule "github.com/pqan/einvoice/services/bff/internal/modules/user"
)

// APIPrefix is the public prefix; bff strips it before forwarding.
const APIPrefix = "/api"

// New returns the handler of the whole service.
func New(cfg config.Config) (http.Handler, error) {
	client := httpclient.New(cfg.HTTPClient)
	invoiceProxy := invoicemodule.New(cfg.InvoiceURL, client.Transport)

	gin.SetMode(cfg.GinMode())
	engine := gin.New()
	// Order matters: ProcessID first, RequestLog next (sees the ID), Recover next so a panic still gets a logged 500.
	// huma writes its own errors, so there is no Errors middleware here.
	engine.Use(
		middlewares.ProcessID(),
		middlewares.RequestLog(),
		filters.Recover(),
		middlewares.BodyLimit(middlewares.MaxBodyBytes),
	)
	health.Register(engine)

	if cfg.DocsEnabled {
		docsmodule.Register(engine, APIPrefix)
	}

	// UseHuma must run before the first huma.Register: huma takes the error type of the spec from it.
	filters.UseHuma()
	apiGroup := engine.Group(APIPrefix)
	// humagin.NewWithGroup lets huma add its routes (and /api/openapi.yaml) to the existing /api group,
	// so the middleware above runs for them too.
	api := humagin.NewWithGroup(engine, apiGroup, humaConfig(cfg.DocsEnabled))
	invoiceClient := invoiceapi.New(cfg.InvoiceURL, client)
	invoicemodule.Register(api, invoiceClient)
	productClient := productapi.New(cfg.ProductURL, client)
	productmodule.Register(api, productClient)
	userClient := userapi.New(cfg.UserURL, client)
	usermodule.Register(api, userClient)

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
		if !strings.HasPrefix(c.Request.URL.Path, APIPrefix+invoicemodule.InvoicesPath+"/") {
			filters.NoRoute(c)
			return
		}
		// Gin presets the status to 404 for NoRoute; reset it so the proxy's own status is not overridden.
		c.Status(http.StatusOK)
		stripped(c)
	})

	return engine, nil
}

// humaConfig is the huma setup: the defaults, minus what we do not want.
func humaConfig(docsEnabled bool) huma.Config {
	humaCfg := huma.DefaultConfig("eInvoice bff API", "v1")
	// Our Swagger UI page (libs/openapi) replaces huma's built-in docs page.
	humaCfg.DocsPath = ""
	humaCfg.SchemasPath = ""
	// The default hook adds a "$schema" field to every response body; our envelope stays as it is.
	humaCfg.CreateHooks = nil
	// Gin ignored unknown JSON fields; huma rejects them by default.
	humaCfg.AllowAdditionalPropertiesByDefault = true
	// Spec paths are /invoices, served under /api.
	humaCfg.Servers = []*huma.Server{{URL: APIPrefix}}
	if !docsEnabled {
		humaCfg.OpenAPIPath = ""
	}
	return humaCfg
}

// serve adapts a net/http handler (the reverse proxy) to a Gin route:
// Gin routes are func(*gin.Context), so we wrap h in one that passes on the plain ResponseWriter and Request.
func serve(h http.Handler) gin.HandlerFunc {
	return func(c *gin.Context) {
		h.ServeHTTP(c.Writer, c.Request)
	}
}
