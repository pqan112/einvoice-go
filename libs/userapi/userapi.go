package userapi

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/google/go-querystring/query"

	"github.com/pqan/einvoice/libs/httpclient"
	"github.com/pqan/einvoice/libs/listquery"
)

// Client calls the user service over HTTP.
type Client struct {
	usersURL   *url.URL
	httpClient *http.Client
}

// New returns a client for the user service at baseURL.
func New(baseURL *url.URL, httpClient *http.Client) *Client {
	// JoinPath drops any trailing "/" of baseURL, so "http://host" and "http://host/" give the same result.
	return &Client{usersURL: baseURL.JoinPath("users"), httpClient: httpClient}
}

// CreateUser creates a user from req (sent as the JSON body) and returns it. The user service answers 201.
// "(c *Client)" is the receiver: it makes CreateUser a method of Client. c holds the users URL and the HTTP client.
func (c *Client) CreateUser(ctx context.Context, req CreateUserRequest) (User, error) {
	return httpclient.DoJSON[User](ctx, c.httpClient, http.MethodPost, c.usersURL, req, "create user")
}

// GetUser fetches one user by id.
func (c *Client) GetUser(ctx context.Context, id string) (User, error) {
	// PathEscape keeps an id such as "a/b" inside one path segment.
	userURL := c.usersURL.JoinPath(url.PathEscape(id))
	return httpclient.DoJSON[User](ctx, c.httpClient, http.MethodGet, userURL, nil, "get user "+id)
}

// ListUsers fetches one page of users. The query is sent as typed values, never as a raw query string.
func (c *Client) ListUsers(ctx context.Context, q listquery.Params) (listquery.Page[User], error) {
	values, err := query.Values(q)
	if err != nil {
		return listquery.Page[User]{}, fmt.Errorf("list users: encode query: %w", err)
	}
	// Copy the URL value: setting RawQuery on the copy leaves c.usersURL untouched.
	listURL := *c.usersURL
	listURL.RawQuery = values.Encode()
	return httpclient.DoJSON[listquery.Page[User]](ctx, c.httpClient, http.MethodGet, &listURL, nil, "list users")
}
