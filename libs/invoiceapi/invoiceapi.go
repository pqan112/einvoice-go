// Package invoiceapi is the typed client and shared DTOs for the invoice service.
package invoiceapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/pqan/einvoice/libs/apperr"
	"github.com/pqan/einvoice/libs/dto"
	"github.com/pqan/einvoice/libs/listquery"
)

// ClientInfo is the customer on an invoice (named so it does not clash with Client, the HTTP client).
type ClientInfo struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Address string `json:"address"`
}

// Item is one invoice line. Money is in integer minor units, VATRate is a percent (0..100).
type Item struct {
	ProductID string `json:"productId"`
	Name      string `json:"name"`
	Quantity  int64  `json:"quantity"`
	UnitPrice int64  `json:"unitPrice"`
	VATRate   int64  `json:"vatRate"`
	Total     int64  `json:"total"`
}

// Invoice is the contract of POST /invoices and GET /invoices/{id}.
type Invoice struct {
	ID          string     `json:"id"`
	Client      ClientInfo `json:"client"`
	Items       []Item     `json:"items"`
	TotalAmount int64      `json:"totalAmount"`
	VATAmount   int64      `json:"vatAmount"`
	Status      Status     `json:"status"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

// ListQuery is the query string of GET /invoices: bff binds it, the client sends it, invoice binds it again.
type ListQuery struct {
	// Embedded struct (no field name): its fields are promoted, so q.Page means q.Params.Page, and Gin binds them too.
	listquery.Params
	Status Status `form:"status" binding:"omitempty,oneof=created sent paid"`
	// A pointer means "optional", but Gin binds an empty value (?createdTo=) to a zero time, so nil and zero both mean "not sent". Format is RFC3339, e.g. 2026-01-02T15:04:05Z.
	CreatedFrom *time.Time `form:"createdFrom"`
	CreatedTo   *time.Time `form:"createdTo"`
}

// Values has a value receiver (q ListQuery): it only reads q, so the copy is safe.
// It builds the outgoing query string. Empty and zero values are skipped, so "0001-01-01T00:00:00Z" is never sent.
func (q ListQuery) Values() url.Values {
	values := url.Values{}
	values.Set("page", strconv.Itoa(q.Page))
	values.Set("limit", strconv.Itoa(q.Limit))
	values.Set("sortOrder", q.SortOrder)
	if q.SortBy != "" {
		values.Set("sortBy", q.SortBy)
	}
	if q.Q != "" {
		values.Set("q", q.Q)
	}
	if q.Status != "" {
		values.Set("status", string(q.Status))
	}
	if q.CreatedFrom != nil && !q.CreatedFrom.IsZero() {
		values.Set("createdFrom", q.CreatedFrom.Format(time.RFC3339Nano))
	}
	if q.CreatedTo != nil && !q.CreatedTo.IsZero() {
		values.Set("createdTo", q.CreatedTo.Format(time.RFC3339Nano))
	}
	return values
}

// Client calls the invoice service over HTTP.
type Client struct {
	invoicesURL *url.URL
	httpClient  *http.Client
}

// New returns a client for the invoice service at baseURL.
func New(baseURL *url.URL, httpClient *http.Client) *Client {
	// JoinPath drops any trailing "/" of baseURL, so "http://host" and "http://host/" give the same result.
	return &Client{invoicesURL: baseURL.JoinPath("invoices"), httpClient: httpClient}
}

// GetInvoice fetches one invoice by id.
// "(c *Client)" before the name is the receiver: it makes GetInvoice a method of Client,
// although Go declares methods outside the struct. c holds the invoice URL and the HTTP client.
func (c *Client) GetInvoice(ctx context.Context, id string) (Invoice, error) {
	// PathEscape keeps an id such as "a/b" inside one path segment.
	invoiceURL := c.invoicesURL.JoinPath(url.PathEscape(id))
	return getJSON[Invoice](ctx, c, invoiceURL, "get invoice "+id)
}

// ListInvoices fetches one page of invoices. c is a pointer because one Client is shared and only read. The query is sent as typed values, never as a raw query string.
func (c *Client) ListInvoices(ctx context.Context, q ListQuery) (listquery.Page[Invoice], error) {
	// Copy the URL value: setting RawQuery on the copy leaves c.invoicesURL untouched.
	listURL := *c.invoicesURL
	listURL.RawQuery = q.Values().Encode()
	return getJSON[listquery.Page[Invoice]](ctx, c, &listURL, "list invoices")
}

// getJSON sends GET to u and decodes the invoice envelope. T is the type of "data" at the call site,
// for example Invoice. c is a pointer because one Client is shared and only read. what names the call in error messages. It is a function, not a method,
// because Go methods cannot have their own type parameters.
func getJSON[T any](ctx context.Context, c *Client, u *url.URL, what string) (T, error) {
	var zero T
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return zero, fmt.Errorf("invoiceapi: build request to %s: %w", what, err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return zero, fmt.Errorf("invoiceapi: %s: %w", what, err)
	}
	// defer runs when getJSON returns; the body must be closed to give the connection back to the pool.
	defer func() { _ = resp.Body.Close() }()

	// Decode before the status check: an error answer also has an envelope, and its message is what we repeat.
	var envelope dto.Response[T]
	decodeErr := json.NewDecoder(resp.Body).Decode(&envelope)
	if resp.StatusCode != http.StatusOK {
		return zero, statusError(what, resp.StatusCode, envelope.Message)
	}
	if decodeErr != nil {
		return zero, fmt.Errorf("invoiceapi: decode %s: %w", what, decodeErr)
	}
	return envelope.Data, nil
}

// upstreamError is a 4xx answer of the invoice service. Error() is the upstream message as is,
// so bff repeats it to its client; Unwrap() is the domain sentinel for errors.Is.
type upstreamError struct {
	message  string
	sentinel error
}

func (e *upstreamError) Error() string {
	if e.message == "" {
		return e.sentinel.Error()
	}
	return e.message
}

func (e *upstreamError) Unwrap() error { return e.sentinel }

// statusError maps an upstream 404/400 to a domain error so bff answers 404/400 and not 500.
// The envelope message is best effort: a decode failure leaves it empty.
func statusError(what string, status int, message string) error {
	switch status {
	case http.StatusNotFound:
		return &upstreamError{message: message, sentinel: apperr.ErrNotFound}
	case http.StatusBadRequest:
		return &upstreamError{message: message, sentinel: apperr.ErrInvalid}
	default:
		return fmt.Errorf("invoiceapi: %s: status %d: %s", what, status, message)
	}
}
