package keycloak

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"

	"github.com/pqan/einvoice/libs/apperr"
	"github.com/pqan/einvoice/libs/httpclient"
	"github.com/pqan/einvoice/services/authorizer/internal/config"
)

const (
	contentTypeHeader = "Content-Type"
	mimeJSON          = "application/json"
	locationHeader    = "Location"
	// credentialPassword is the Keycloak credential type for a password.
	credentialPassword = "password"
)

// client calls the Keycloak Admin REST API. It plays the repo role of this service: it talks to the outside store.
type client struct {
	usersURL   *url.URL
	httpClient *http.Client
}

// keycloakCredential is one credential of a new user. temporary=false means the user does not have to change it at first login.
type keycloakCredential struct {
	Type      string `json:"type"`
	Value     string `json:"value"`
	Temporary bool   `json:"temporary"`
}

// keycloakUser is the body of POST /admin/realms/{realm}/users.
type keycloakUser struct {
	Username      string               `json:"username"`
	Email         string               `json:"email"`
	FirstName     string               `json:"firstName"`
	LastName      string               `json:"lastName"`
	Enabled       bool                 `json:"enabled"`
	EmailVerified bool                 `json:"emailVerified"`
	Credentials   []keycloakCredential `json:"credentials"`
}

// newClient builds a client that logs in as the confidential client (service account) with client_credentials.
// base is our shared http.Client: the token calls and the admin calls both use its timeouts and transports.
func newClient(cfg config.Config, base *http.Client) *client {
	tokenURL := cfg.KeycloakURL.JoinPath("realms", cfg.KeycloakRealm, "protocol", "openid-connect", "token")
	credentials := clientcredentials.Config{
		ClientID:     cfg.KeycloakClientID,
		ClientSecret: cfg.KeycloakClientSecret,
		TokenURL:     tokenURL.String(),
	}

	// oauth2 keeps this ctx for every later token refresh, so it must not be a request ctx (it would be cancelled).
	// oauth2.HTTPClient is the key oauth2 reads to find the http.Client it should use for the token call.
	tokenCtx := context.WithValue(context.Background(), oauth2.HTTPClient, base)
	// The returned client adds "Authorization: Bearer <token>" to each request, and gets a new token before it expires.
	authClient := credentials.Client(tokenCtx)

	usersURL := cfg.KeycloakURL.JoinPath("admin", "realms", cfg.KeycloakRealm, "users")
	return &client{usersURL: usersURL, httpClient: authClient}
}

// CreateUser creates the user (username = email) with a permanent password and returns the Keycloak id.
// 409 (email or username taken) is apperr.ErrConflict, 400 is apperr.ErrInvalid.
func (c *client) CreateUser(ctx context.Context, email, password, firstName, lastName string) (string, error) {
	credential := keycloakCredential{Type: credentialPassword, Value: password, Temporary: false}
	body := keycloakUser{
		Username:      email,
		Email:         email,
		FirstName:     firstName,
		LastName:      lastName,
		Enabled:       true,
		EmailVerified: false,
		Credentials:   []keycloakCredential{credential},
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return "", fmt.Errorf("encode keycloak user: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.usersURL.String(), bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("build keycloak create request: %w", err)
	}
	req.Header.Set(contentTypeHeader, mimeJSON)

	resp, err := httpclient.Send(c.httpClient, req, "keycloak create user")
	if err != nil {
		return "", err
	}
	// defer runs when CreateUser returns; it closes the body so the connection can be reused.
	defer closeBody(resp)

	return createUserAnswer(resp)
}

// createUserAnswer turns the status of the create call into the new id or a domain error.
func createUserAnswer(resp *http.Response) (string, error) {
	switch resp.StatusCode {
	case http.StatusCreated:
		return idFromLocation(resp.Header.Get(locationHeader))
	case http.StatusConflict:
		return "", fmt.Errorf("email already registered in Keycloak: %w", apperr.ErrConflict)
	case http.StatusBadRequest:
		return "", fmt.Errorf("keycloak rejected the user: %w", apperr.ErrInvalid)
	default:
		return "", fmt.Errorf("keycloak create user: unexpected status %d", resp.StatusCode)
	}
}

// DeleteUser removes the user. 404 counts as success, so a repeated call (compensation) is safe.
func (c *client) DeleteUser(ctx context.Context, id string) error {
	userURL := c.usersURL.JoinPath(url.PathEscape(id))
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, userURL.String(), nil)
	if err != nil {
		return fmt.Errorf("build keycloak delete request: %w", err)
	}

	resp, err := httpclient.Send(c.httpClient, req, "keycloak delete user")
	if err != nil {
		return err
	}
	defer closeBody(resp)

	if resp.StatusCode == http.StatusNoContent || resp.StatusCode == http.StatusNotFound {
		return nil
	}
	return fmt.Errorf("keycloak delete user: unexpected status %d", resp.StatusCode)
}

// idFromLocation takes the user id from the Location header (".../users/<id>") of a 201 answer.
func idFromLocation(location string) (string, error) {
	parsed, err := url.Parse(location)
	if err != nil {
		return "", fmt.Errorf("keycloak location %q: %w", location, err)
	}
	id := path.Base(parsed.Path)
	// path.Base gives "." for an empty path and "/" for a root path: neither is an id.
	if id == "." || id == "/" {
		return "", fmt.Errorf("keycloak location %q has no user id", location)
	}
	return id, nil
}

// closeBody drains and closes the body: an unread body keeps the connection from being reused.
func closeBody(resp *http.Response) {
	// The error is ignored on purpose: the answer is already handled, nothing is left to do about a failed drain.
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
}
