// Package app wires the bff-mobile service: shared middleware, health, docs and the huma routes (like NestJS apps/bff-mobile app.module.ts).
package app

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/filters"
	"github.com/pqan/einvoice/libs/health"
	"github.com/pqan/einvoice/libs/httpclient"
	"github.com/pqan/einvoice/libs/middlewares"
	"github.com/pqan/einvoice/libs/productapi"
	"github.com/pqan/einvoice/services/bff-mobile/internal/config"
	docsmodule "github.com/pqan/einvoice/services/bff-mobile/internal/modules/docs"
	productmodule "github.com/pqan/einvoice/services/bff-mobile/internal/modules/product"
)

// APIPrefix is the public prefix of every route.
const APIPrefix = "/api"

// New returns the handler of the whole service.
func New(cfg config.Config) (http.Handler, error) {
	client := httpclient.New(cfg.HTTPClient)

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
	productClient := productapi.New(cfg.ProductURL, client)
	productmodule.Register(api, productClient)

	engine.NoRoute(filters.NoRoute)

	return engine, nil
}

// humaConfig is the huma setup: the defaults, minus what we do not want.
func humaConfig(docsEnabled bool) huma.Config {
	humaCfg := huma.DefaultConfig("eInvoice bff-mobile API", "v1")
	// Our Swagger UI page (libs/openapi) replaces huma's built-in docs page.
	humaCfg.DocsPath = ""
	humaCfg.SchemasPath = ""
	// The default hook adds a "$schema" field to every response body; our envelope stays as it is.
	humaCfg.CreateHooks = nil
	// Gin ignored unknown JSON fields; huma rejects them by default.
	humaCfg.AllowAdditionalPropertiesByDefault = true
	// Spec paths are /products, served under /api.
	humaCfg.Servers = []*huma.Server{{URL: APIPrefix}}
	if !docsEnabled {
		humaCfg.OpenAPIPath = ""
	}
	return humaCfg
}
