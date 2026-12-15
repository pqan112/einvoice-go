// Package app wires the product service: shared middleware, health and the product module.
package app

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/pqan/einvoice/libs/filters"
	"github.com/pqan/einvoice/libs/health"
	"github.com/pqan/einvoice/libs/middlewares"
	"github.com/pqan/einvoice/services/product/internal/config"
	productmodule "github.com/pqan/einvoice/services/product/internal/modules/product"
)

// maxBodyBytes caps a request body (1 MiB); a bigger one gets 413.
const maxBodyBytes = 1 << 20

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
		middlewares.BodyLimit(maxBodyBytes),
	)
	engine.NoRoute(filters.NoRoute)
	if err := filters.RegisterValidators(); err != nil {
		return nil, fmt.Errorf("register validators: %w", err)
	}
	health.Register(engine)

	productmodule.Register(engine, productmodule.New(pool))

	return engine, nil
}
