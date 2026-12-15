// Package product is the product module: controller -> service -> repo (like NestJS product.module.ts).
package product

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/pqan/einvoice/services/product/internal/db"
)

// New wires repo, service and controller. The pool is the only dependency, so there is no infra struct (invoice has one).
func New(pool *pgxpool.Pool) *Controller {
	// db.New(pool) is the sqlc-generated Queries; pool satisfies its DBTX interface (Exec, Query, QueryRow).
	productRepo := newRepo(db.New(pool))
	svc := newService(productRepo)
	return newController(svc)
}
