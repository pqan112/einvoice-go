// Package invoice is the invoice module: controller -> service -> repo (like NestJS invoice.module.ts).
package invoice

import (
	"context"
	"fmt"

	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/services/invoice/internal/infra"
)

// New wires repo, service and controller, and creates the collection indexes.
// deps is a pointer: the module only reads the shared Infra built in main, it does not copy it.
// The layers below keep explicit parameters, so what each one needs stays visible.
func New(ctx context.Context, deps *infra.Infra) (*Controller, error) {
	invoiceRepo := newRepo(deps.DB)
	if err := invoiceRepo.EnsureIndexes(ctx); err != nil {
		return nil, fmt.Errorf("ensure invoice indexes: %w", err)
	}

	svc := newService(invoiceRepo)
	return newController(svc), nil
}

// Register adds the invoice routes to r.
func Register(r gin.IRoutes, ctl *Controller) {
	r.POST("/invoices", ctl.create)
	r.GET("/invoices", ctl.list)
	r.GET("/invoices/:id", ctl.get)
	r.PUT("/invoices/:id", ctl.edit)
	r.DELETE("/invoices/:id", ctl.delete)
}
