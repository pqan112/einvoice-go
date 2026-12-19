// Package authorizerapi is the contract and the HTTP client of the authorizer service (users in Keycloak).
package authorizerapi

import (
	"context"
	"net/http"
	"net/url"

	"github.com/pqan/einvoice/libs/httpclient"
)

// CreateKeycloakUserRequest is the body of POST /keycloak/users. Password is sent to Keycloak and never stored or logged by us.
// Password min=3 is a dev rule (no password policy in the Keycloak realm); raise it for production.
type CreateKeycloakUserRequest struct {
	Email     string `json:"email" binding:"required,email,max=254"`
	Password  string `json:"password" binding:"required,min=3,max=128"`
	FirstName string `json:"firstName" binding:"required,notblank,max=100"`
	LastName  string `json:"lastName" binding:"required,notblank,max=100"`
}

// KeycloakUser is the answer of POST /keycloak/users: the id Keycloak gave the new user.
type KeycloakUser struct {
	ID string `json:"id"`
}

// IDParam is the path parameter :id of /keycloak/users/{id}. A Keycloak user id is a uuid.
type IDParam struct {
	ID string `uri:"id" binding:"required,uuid"`
}

// Client calls the authorizer service over HTTP.
type Client struct {
	usersURL   *url.URL
	httpClient *http.Client
}

// New returns a client for the authorizer service at baseURL.
func New(baseURL *url.URL, httpClient *http.Client) *Client {
	// JoinPath drops any trailing "/" of baseURL, so "http://host" and "http://host/" give the same result.
	return &Client{usersURL: baseURL.JoinPath("keycloak", "users"), httpClient: httpClient}
}

// CreateUser creates the user in Keycloak and returns its id. The authorizer answers 201.
// "(c *Client)" is the receiver: it makes CreateUser a method of Client. c holds the URL and the HTTP client.
func (c *Client) CreateUser(ctx context.Context, req CreateKeycloakUserRequest) (KeycloakUser, error) {
	return httpclient.DoJSON[KeycloakUser](ctx, c.httpClient, http.MethodPost, c.usersURL, req, "create keycloak user")
}

// DeleteUser removes the user from Keycloak. It is idempotent: an unknown id is not an error.
func (c *Client) DeleteUser(ctx context.Context, id string) error {
	// PathEscape keeps an id such as "a/b" inside one path segment.
	userURL := c.usersURL.JoinPath(url.PathEscape(id))
	// 204 has no body, so DoJSON gives the zero value of struct{}; only the error matters.
	_, err := httpclient.DoJSON[struct{}](ctx, c.httpClient, http.MethodDelete, userURL, nil, "delete keycloak user "+id)
	return err
}
