// Package app wires the invoice service: modules first, then the shared middleware (like NestJS app.module.ts).
package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/pqan/einvoice/libs/filters"
	"github.com/pqan/einvoice/libs/health"
	"github.com/pqan/einvoice/libs/middlewares"
	"github.com/pqan/einvoice/libs/openapi"
	docsmodule "github.com/pqan/einvoice/services/invoice/internal/app/modules/docs"
	invoicemodule "github.com/pqan/einvoice/services/invoice/internal/app/modules/invoice"
	"github.com/pqan/einvoice/services/invoice/internal/config"
)

// New returns the handler of the whole service.
func New(ctx context.Context, cfg config.Config, logger *slog.Logger, db *mongo.Database) (http.Handler, error) {
	gin.SetMode(cfg.GinMode())
	engine := gin.New()
	// Order matters: ProcessID first, RequestLog next (sees the ID), Recover innermost so a panic still gets a logged 500.
	engine.Use(middlewares.ProcessID(), middlewares.RequestLog(logger), filters.Recover(logger))
	health.Register(engine)
	if cfg.DocsEnabled {
		// Only the raw spec: the one Swagger UI page lives in bff.
		openapi.RegisterSpec(engine, "", docsmodule.Spec)
	}

	invoiceHandler, err := invoicemodule.New(ctx, db, logger)
	if err != nil {
		return nil, fmt.Errorf("init invoice module: %w", err)
	}
	invoicemodule.Register(engine, invoiceHandler)

	return engine, nil
}
