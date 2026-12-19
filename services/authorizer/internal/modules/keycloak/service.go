package keycloak

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/pqan/einvoice/libs/authorizerapi"
)

// userStore is what the service needs from Keycloak (the layer boundary, same as the other modules).
type userStore interface {
	CreateUser(ctx context.Context, email, password, firstName, lastName string) (string, error)
	DeleteUser(ctx context.Context, id string) error
}

type service struct {
	store userStore
}

func newService(store userStore) *service {
	return &service{store: store}
}

// CreateUser creates the user in Keycloak and returns its id.
func (s *service) CreateUser(ctx context.Context, req authorizerapi.CreateKeycloakUserRequest) (string, error) {
	slog.DebugContext(ctx, "keycloak.service create user")
	id, err := s.store.CreateUser(ctx, req.Email, req.Password, req.FirstName, req.LastName)
	if err != nil {
		return "", fmt.Errorf("create keycloak user: %w", err)
	}
	return id, nil
}

// DeleteUser removes the user from Keycloak.
func (s *service) DeleteUser(ctx context.Context, id string) error {
	slog.DebugContext(ctx, "keycloak.service delete user")
	if err := s.store.DeleteUser(ctx, id); err != nil {
		return fmt.Errorf("delete keycloak user: %w", err)
	}
	return nil
}
