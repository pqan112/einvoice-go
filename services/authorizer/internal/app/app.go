// Package app wires the authorizer service: shared middleware, health and the keycloak module.
package app

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/filters"
	"github.com/pqan/einvoice/libs/health"
	"github.com/pqan/einvoice/libs/httpclient"
	"github.com/pqan/einvoice/libs/middlewares"
	"github.com/pqan/einvoice/services/authorizer/internal/config"
	keycloakmodule "github.com/pqan/einvoice/services/authorizer/internal/modules/keycloak"
)

// New returns the handler of the whole service.
func New(cfg config.Config) (http.Handler, error) {
	gin.SetMode(cfg.GinMode())
	engine := gin.New()
	// Same order as the other services: ProcessID, RequestLog, Recover, Errors, BodyLimit.
	engine.Use(
		middlewares.ProcessID(),
		middlewares.RequestLog(),
		filters.Recover(),
		filters.Errors(),
		middlewares.BodyLimit(middlewares.MaxBodyBytes),
	)
	engine.NoRoute(filters.NoRoute)
	if err := filters.RegisterValidators(); err != nil {
		return nil, fmt.Errorf("register validators: %w", err)
	}
	health.Register(engine)

	httpClient := httpclient.New(cfg.HTTPClient)
	keycloakController := keycloakmodule.New(cfg, httpClient)
	keycloakmodule.Register(engine, keycloakController)

	return engine, nil
}
