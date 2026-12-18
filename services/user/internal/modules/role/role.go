// Package role is the role module: controller -> service -> repo. It is read-only and internal (no bff route yet).
package role

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/pqan/einvoice/services/user/internal/db"
)

// New wires repo, service and controller. The pool is the only dependency.
func New(pool *pgxpool.Pool) *Controller {
	// db.New(pool) is the sqlc-generated Queries; pool satisfies its DBTX interface (Exec, Query, QueryRow).
	roleRepo := newRepo(db.New(pool))
	svc := newService(roleRepo)
	return newController(svc)
}
