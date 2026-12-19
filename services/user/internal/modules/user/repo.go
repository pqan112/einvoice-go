package user

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/pqan/einvoice/libs/apperr"
	"github.com/pqan/einvoice/libs/listquery"
	"github.com/pqan/einvoice/libs/userapi"
	"github.com/pqan/einvoice/services/user/internal/db"
)

// Postgres error codes: a broken UNIQUE index, and a foreign key that points to a row that does not exist.
const (
	uniqueViolation     = "23505"
	foreignKeyViolation = "23503"
)

type repo struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func newRepo(pool *pgxpool.Pool, queries *db.Queries) *repo {
	return &repo{pool: pool, queries: queries}
}

// parseID turns the text id into a uuid; a malformed id is apperr.ErrInvalid and never reaches Postgres.
func parseID(id string) (uuid.UUID, error) {
	parsed, err := uuid.Parse(id)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("invalid id %q: %w", id, apperr.ErrInvalid)
	}
	return parsed, nil
}

// mapDBError turns a Postgres error into a domain error: no row (404), duplicate email (409), unknown role id (400),
// anything else unchanged.
func mapDBError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("user: %w", apperr.ErrNotFound)
	}
	// errors.As finds a *pgconn.PgError anywhere in the chain and fills pgErr.
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
		return fmt.Errorf("user email already exists: %w", apperr.ErrConflict)
	}
	if errors.As(err, &pgErr) && pgErr.Code == foreignKeyViolation {
		return fmt.Errorf("unknown role id: %w", apperr.ErrInvalid)
	}
	return err
}

// EmailExists reports whether a user already has this email (case-insensitive, same rule as the unique index).
func (r *repo) EmailExists(ctx context.Context, email string) (bool, error) {
	slog.DebugContext(ctx, "user.repo email exists")
	exists, err := r.queries.UserEmailExists(ctx, email)
	if err != nil {
		return false, fmt.Errorf("check user email: %w", err)
	}
	return exists, nil
}

// Insert stores a user and its roles in one transaction and returns the user with its roles.
// keycloakID is the id Keycloak gave the user; it comes from our own service, so a bad value is a plain error, not ErrInvalid.
// If any step fails, nothing is stored: a bad role id does not leave a user row behind.
func (r *repo) Insert(ctx context.Context, req userapi.CreateUserRequest, keycloakID string) (db.GetUserRow, error) {
	slog.DebugContext(ctx, "user.repo insert")
	keycloakUUID, err := uuid.Parse(keycloakID)
	if err != nil {
		return db.GetUserRow{}, fmt.Errorf("parse keycloak id %q: %w", keycloakID, err)
	}
	roleIDs := make([]uuid.UUID, 0, len(req.Roles))
	for _, role := range req.Roles {
		roleID, err := parseID(role)
		if err != nil {
			return db.GetUserRow{}, err
		}
		roleIDs = append(roleIDs, roleID)
	}

	var created db.GetUserRow
	// The func literal is a closure: it captures req, roleIDs and created, and BeginFunc calls it inside a transaction.
	// BeginFunc commits when it returns nil and rolls back on any error, so the closure never calls Commit or Rollback.
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		// WithTx gives a Queries that runs on this transaction instead of the pool.
		txQueries := r.queries.WithTx(tx)

		params := db.CreateUserParams{
			FirstName:  req.FirstName,
			LastName:   req.LastName,
			Email:      req.Email,
			KeycloakID: pgtype.UUID{Bytes: keycloakUUID, Valid: true},
		}
		userID, err := txQueries.CreateUser(ctx, params)
		if err != nil {
			return fmt.Errorf("insert user: %w", err)
		}

		if len(roleIDs) > 0 {
			rolesParams := db.AddUserRolesParams{UserID: userID, RoleIds: roleIDs}
			if err := txQueries.AddUserRoles(ctx, rolesParams); err != nil {
				return fmt.Errorf("insert user roles: %w", err)
			}
		}

		created, err = txQueries.GetUser(ctx, userID)
		if err != nil {
			return fmt.Errorf("read back user: %w", err)
		}
		return nil
	})
	if err != nil {
		// Map after BeginFunc returns: errors.As sees the pg error through the wrapping above.
		return db.GetUserRow{}, fmt.Errorf("create user: %w", mapDBError(err))
	}
	return created, nil
}

// FindByID returns apperr.ErrInvalid for a malformed id and apperr.ErrNotFound for a missing user.
func (r *repo) FindByID(ctx context.Context, id string) (db.GetUserRow, error) {
	slog.DebugContext(ctx, "user.repo find by id")
	userID, err := parseID(id)
	if err != nil {
		return db.GetUserRow{}, err
	}

	user, err := r.queries.GetUser(ctx, userID)
	if err != nil {
		return db.GetUserRow{}, fmt.Errorf("find user %s: %w", id, mapDBError(err))
	}
	return user, nil
}

// List returns one page of users and the total number matching search.
// Count and page are two separate queries with the same WHERE (count(*) OVER() would lose the total on a page past the end).
func (r *repo) List(ctx context.Context, search string, sort listquery.Sort, skip, limit int64) ([]db.ListUsersRow, int64, error) {
	slog.DebugContext(ctx, "user.repo list")
	total, err := r.queries.CountUsers(ctx, search)
	if err != nil {
		return nil, 0, fmt.Errorf("count users: %w", err)
	}

	params := db.ListUsersParams{
		Search:    search,
		SortField: sort.Field,
		SortDesc:  sort.Desc,
		RowOffset: skip,
		RowLimit:  limit,
	}
	users, err := r.queries.ListUsers(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("list users: %w", err)
	}
	return users, total, nil
}
