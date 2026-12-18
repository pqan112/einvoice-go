package role

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/pqan/einvoice/libs/apperr"
	"github.com/pqan/einvoice/services/user/internal/db"
)

type repo struct {
	queries *db.Queries
}

func newRepo(queries *db.Queries) *repo {
	return &repo{queries: queries}
}

// FindByID returns apperr.ErrInvalid for a malformed id and apperr.ErrNotFound for a missing role.
// Any other DB error is returned as is; the error filter answers a fixed 500 message, never the pgx text.
func (r *repo) FindByID(ctx context.Context, id string) (db.GetRoleRow, error) {
	slog.DebugContext(ctx, "role.repo find by id")
	// A malformed id never reaches Postgres.
	roleID, err := uuid.Parse(id)
	if err != nil {
		return db.GetRoleRow{}, fmt.Errorf("invalid role id: %w", apperr.ErrInvalid)
	}

	role, err := r.queries.GetRole(ctx, roleID)
	if errors.Is(err, pgx.ErrNoRows) {
		return db.GetRoleRow{}, fmt.Errorf("role %s: %w", id, apperr.ErrNotFound)
	}
	if err != nil {
		return db.GetRoleRow{}, fmt.Errorf("find role %s: %w", id, err)
	}
	return role, nil
}

// FindAll returns every role sorted by name.
func (r *repo) FindAll(ctx context.Context) ([]db.ListRolesRow, error) {
	slog.DebugContext(ctx, "role.repo find all")
	roles, err := r.queries.ListRoles(ctx)
	if err != nil {
		return nil, fmt.Errorf("list roles: %w", err)
	}
	return roles, nil
}
