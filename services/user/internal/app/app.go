// Package app wires the user service: shared middleware, health, the role module and the user module (which calls the authorizer).
package app

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/pqan/einvoice/libs/authorizerapi"
	"github.com/pqan/einvoice/libs/filters"
	"github.com/pqan/einvoice/libs/health"
	"github.com/pqan/einvoice/libs/httpclient"
	"github.com/pqan/einvoice/libs/middlewares"
	"github.com/pqan/einvoice/services/user/internal/config"
	rolemodule "github.com/pqan/einvoice/services/user/internal/modules/role"
	usermodule "github.com/pqan/einvoice/services/user/internal/modules/user"
)

// New returns the handler of the whole service.
func New(cfg config.Config, pool *pgxpool.Pool) (http.Handler, error) {
	gin.SetMode(cfg.GinMode())
	engine := gin.New()
	// Same order as invoice: ProcessID, RequestLog, Recover, Errors, BodyLimit.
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

	roleController := rolemodule.New(pool)
	rolemodule.Register(engine, roleController)

	httpClient := httpclient.New(cfg.HTTPClient)
	authorizerClient := authorizerapi.New(cfg.AuthorizerURL, httpClient)
	userController := usermodule.New(pool, authorizerClient)
	usermodule.Register(engine, userController)

	return engine, nil
}
