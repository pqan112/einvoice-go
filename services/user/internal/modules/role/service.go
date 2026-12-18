package role

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/pqan/einvoice/services/user/internal/db"
)

// roleRepo is what the service needs from storage (the layer boundary, same as the product module).
type roleRepo interface {
	FindByID(ctx context.Context, id string) (db.GetRoleRow, error)
	FindAll(ctx context.Context) ([]db.ListRolesRow, error)
}

type service struct {
	repo roleRepo
}

func newService(repo roleRepo) *service {
	return &service{repo: repo}
}

// Get returns one role with its permission names.
func (s *service) Get(ctx context.Context, id string) (db.GetRoleRow, error) {
	slog.DebugContext(ctx, "role.service get")
	role, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return db.GetRoleRow{}, fmt.Errorf("get role: %w", err)
	}
	return role, nil
}

// List returns every role with its permission names, sorted by role name.
func (s *service) List(ctx context.Context) ([]db.ListRolesRow, error) {
	slog.DebugContext(ctx, "role.service list")
	roles, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("list roles: %w", err)
	}
	return roles, nil
}
