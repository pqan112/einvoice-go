// Package invoice is the invoice module: controller -> service -> repo (like NestJS invoice.module.ts).
package invoice

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// New wires repo, service and controller, and creates the collection indexes.
func New(ctx context.Context, db *mongo.Database, logger *slog.Logger) (*Controller, error) {
	invoiceRepo := newRepo(db)
	if err := invoiceRepo.EnsureIndexes(ctx); err != nil {
		return nil, fmt.Errorf("ensure invoice indexes: %w", err)
	}

	svc := newService(invoiceRepo, logger)
	return newController(svc, logger), nil
}

// Register adds the invoice routes to r.
func Register(r gin.IRoutes, ctl *Controller) {
	r.POST("/invoices", ctl.create)
	r.GET("/invoices/:id", ctl.get)
}
