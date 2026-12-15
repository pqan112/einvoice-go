// Package app wires the invoice service: shared middleware, health and the invoice module (like NestJS app.module.ts).
package app

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/filters"
	"github.com/pqan/einvoice/libs/health"
	"github.com/pqan/einvoice/libs/middlewares"
	"github.com/pqan/einvoice/services/invoice/internal/config"
	"github.com/pqan/einvoice/services/invoice/internal/infra"
	invoicemodule "github.com/pqan/einvoice/services/invoice/internal/modules/invoice"
)

// New returns the handler of the whole service. deps is shared with every module (pointer, not a copy).
func New(ctx context.Context, cfg config.Config, deps *infra.Infra) (http.Handler, error) {
	gin.SetMode(cfg.GinMode())
	engine := gin.New()
	// Order matters: ProcessID first, RequestLog next (sees the ID), Recover next so a panic still gets a logged 500,
	// Errors inside RequestLog so the log line sees the final status; a panic skips Errors and reaches Recover.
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

	invoiceController, err := invoicemodule.New(ctx, deps)
	if err != nil {
		return nil, fmt.Errorf("init invoice module: %w", err)
	}
	invoicemodule.Register(engine, invoiceController)

	return engine, nil
}
