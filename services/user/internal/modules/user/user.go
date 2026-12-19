// Package user is the user module: controller -> service -> repo (like NestJS user.module.ts).
package user

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/pqan/einvoice/services/user/internal/db"
)

// New wires repo, service and controller. The pool is the only dependency.
func New(pool *pgxpool.Pool) *Controller {
	// The repo gets the pool itself (for transactions) and the sqlc Queries built on it (db.New(pool); pool satisfies its DBTX interface).
	userRepo := newRepo(pool, db.New(pool))
	svc := newService(userRepo)
	return newController(svc)
}
