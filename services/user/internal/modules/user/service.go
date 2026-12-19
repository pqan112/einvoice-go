package user

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/pqan/einvoice/libs/listquery"
	"github.com/pqan/einvoice/libs/userapi"
	"github.com/pqan/einvoice/services/user/internal/db"
)

// userRepo is what the service needs from storage (the layer boundary, same as the product module).
type userRepo interface {
	Insert(ctx context.Context, req userapi.CreateUserRequest) (db.GetUserRow, error)
	FindByID(ctx context.Context, id string) (db.GetUserRow, error)
	List(ctx context.Context, search string, sort listquery.Sort, skip, limit int64) ([]db.ListUsersRow, int64, error)
}

type service struct {
	repo userRepo
}

func newService(repo userRepo) *service {
	return &service{repo: repo}
}

// Create stores a new user with its roles. A duplicate email is apperr.ErrConflict, an unknown role id is apperr.ErrInvalid (the repo maps the DB errors).
func (s *service) Create(ctx context.Context, req userapi.CreateUserRequest) (db.GetUserRow, error) {
	slog.DebugContext(ctx, "user.service create")
	user, err := s.repo.Insert(ctx, req)
	if err != nil {
		return db.GetUserRow{}, fmt.Errorf("create user: %w", err)
	}
	return user, nil
}

// Get returns one user by id.
func (s *service) Get(ctx context.Context, id string) (db.GetUserRow, error) {
	slog.DebugContext(ctx, "user.service get")
	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return db.GetUserRow{}, fmt.Errorf("get user: %w", err)
	}
	return user, nil
}

// defaultSortKey is the sortBy used when the client sends none.
const defaultSortKey = "createdAt"

// userSortFields maps the sortBy values clients may send to the column names that the CASE in
// db/queries/user.sql (ListUsers) matches. Both places must stay in sync.
var userSortFields = map[string]string{
	defaultSortKey: "created_at",
	"email":        "email",
	"firstName":    "first_name",
	"lastName":     "last_name",
}

// List returns one page of users after checking the sort key.
func (s *service) List(ctx context.Context, q listquery.Params) (listquery.Page[db.ListUsersRow], error) {
	slog.DebugContext(ctx, "user.service list")
	sort, err := q.ResolveSort(userSortFields, defaultSortKey)
	if err != nil {
		return listquery.Page[db.ListUsersRow]{}, fmt.Errorf("list users: %w", err)
	}

	items, total, err := s.repo.List(ctx, q.Q, sort, q.Skip(), int64(q.Limit))
	if err != nil {
		return listquery.Page[db.ListUsersRow]{}, fmt.Errorf("list users: %w", err)
	}
	return listquery.NewPage(items, q, total), nil
}
