package user

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/pqan/einvoice/libs/apperr"
	"github.com/pqan/einvoice/libs/authorizerapi"
	"github.com/pqan/einvoice/libs/listquery"
	"github.com/pqan/einvoice/libs/userapi"
	"github.com/pqan/einvoice/services/user/internal/db"
)

// userRepo is what the service needs from storage (the layer boundary, same as the product module).
type userRepo interface {
	EmailExists(ctx context.Context, email string) (bool, error)
	Insert(ctx context.Context, req userapi.CreateUserRequest, keycloakID string) (db.GetUserRow, error)
	FindByID(ctx context.Context, id string) (db.GetUserRow, error)
	List(ctx context.Context, search string, sort listquery.Sort, skip, limit int64) ([]db.ListUsersRow, int64, error)
}

// authorizer is what the service needs from the authorizer service (users in Keycloak).
type authorizer interface {
	CreateUser(ctx context.Context, req authorizerapi.CreateKeycloakUserRequest) (authorizerapi.KeycloakUser, error)
	DeleteUser(ctx context.Context, id string) error
}

// compensateTimeout is the time the undo call to the authorizer gets.
const compensateTimeout = 5 * time.Second

type service struct {
	repo       userRepo
	authorizer authorizer
}

func newService(repo userRepo, authorizer authorizer) *service {
	return &service{repo: repo, authorizer: authorizer}
}

// Create makes the user in Keycloak first, then stores the row with the Keycloak id.
// Order: check the email in Postgres, create in Keycloak, insert the row. If the insert fails, the Keycloak user is deleted (compensation).
// A duplicate email is apperr.ErrConflict, an unknown role id is apperr.ErrInvalid (the repo maps the DB errors).
func (s *service) Create(ctx context.Context, req userapi.CreateUserRequest) (db.GetUserRow, error) {
	slog.DebugContext(ctx, "user.service create")
	exists, err := s.repo.EmailExists(ctx, req.Email)
	if err != nil {
		return db.GetUserRow{}, fmt.Errorf("create user: %w", err)
	}
	if exists {
		return db.GetUserRow{}, fmt.Errorf("user email already exists: %w", apperr.ErrConflict)
	}

	keycloakReq := authorizerapi.CreateKeycloakUserRequest{
		Email:     req.Email,
		Password:  req.Password,
		FirstName: req.FirstName,
		LastName:  req.LastName,
	}
	keycloakUser, err := s.authorizer.CreateUser(ctx, keycloakReq)
	if err != nil {
		return db.GetUserRow{}, fmt.Errorf("create user: %w", err)
	}

	user, err := s.repo.Insert(ctx, req, keycloakUser.ID)
	if err != nil {
		s.compensate(ctx, keycloakUser.ID)
		return db.GetUserRow{}, fmt.Errorf("create user: %w", err)
	}
	return user, nil
}

// compensate deletes the Keycloak user after a failed insert, so no account is left without a row.
// shortcut: if this delete fails the orphan is only logged, upgrade to a saga/outbox with Kafka in commit 52.
// Also: if the authorizer times out after Keycloak created the user, no id comes back, so there is nothing to compensate;
// the orphan stays and a retry gets 409 from Keycloak.
func (s *service) compensate(ctx context.Context, keycloakID string) {
	// WithoutCancel: a client that hangs up must not skip the undo. The new timeout still bounds it.
	undoCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), compensateTimeout)
	// defer runs when compensate returns and releases the timer.
	defer cancel()

	if err := s.authorizer.DeleteUser(undoCtx, keycloakID); err != nil {
		slog.ErrorContext(undoCtx, "orphan keycloak user", "keycloakId", keycloakID, "error", err)
	}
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
