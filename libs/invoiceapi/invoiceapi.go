// Package invoiceapi is the typed client and shared DTOs for the invoice service.
package invoiceapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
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
// Total is the gross line: (UnitPrice + unit VAT) * Quantity.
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
	Subtotal    int64      `json:"subtotal"`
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
	return doJSON[Invoice](ctx, c, http.MethodGet, invoiceURL, nil, "get invoice "+id)
}

// ListInvoices fetches one page of invoices. c is a pointer because one Client is shared and only read. The query is sent as typed values, never as a raw query string.
func (c *Client) ListInvoices(ctx context.Context, q ListQuery) (listquery.Page[Invoice], error) {
	// Copy the URL value: setting RawQuery on the copy leaves c.invoicesURL untouched.
	listURL := *c.invoicesURL
	listURL.RawQuery = q.Values().Encode()
	return doJSON[listquery.Page[Invoice]](ctx, c, http.MethodGet, &listURL, nil, "list invoices")
}

// CreateInvoice creates an invoice from req (sent as the JSON body) and returns it. invoice answers 201.
func (c *Client) CreateInvoice(ctx context.Context, req CreateInvoiceRequest) (Invoice, error) {
	return doJSON[Invoice](ctx, c, http.MethodPost, c.invoicesURL, req, "create invoice")
}

// EditInvoice replaces the client and items of a created invoice and returns the updated invoice.
// req is sent as the JSON body.
func (c *Client) EditInvoice(ctx context.Context, id string, req EditInvoiceRequest) (Invoice, error) {
	invoiceURL := c.invoicesURL.JoinPath(url.PathEscape(id))
	return doJSON[Invoice](ctx, c, http.MethodPut, invoiceURL, req, "edit invoice "+id)
}

// DeleteInvoice soft-deletes an invoice, or removes it for good when hard is true. The invoice service answers 204 without a body.
func (c *Client) DeleteInvoice(ctx context.Context, id string, hard bool) error {
	deleteURL := *c.invoicesURL.JoinPath(url.PathEscape(id))
	if hard {
		query := url.Values{}
		query.Set("hard", "true")
		deleteURL.RawQuery = query.Encode()
	}
	// struct{} is the empty type: there is no "data" to decode on a 204.
	_, err := doJSON[struct{}](ctx, c, http.MethodDelete, &deleteURL, nil, "delete invoice "+id)
	return err
}

// encodeBody turns body into a JSON reader. A nil body gives a nil reader, so GET and DELETE send nothing.
func encodeBody(what string, body any) (io.Reader, error) {
	if body == nil {
		return nil, nil
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("invoiceapi: encode %s: %w", what, err)
	}
	return bytes.NewReader(payload), nil
}

// doJSON sends method to u and decodes the invoice envelope. T is the type of "data" at the call site,
// for example Invoice. c is a pointer because one Client is shared and only read. what names the call in error messages.
// body is JSON-encoded when it is not nil (any: PUT sends EditInvoiceRequest, GET and DELETE send nothing).
// It is a function, not a method, because Go methods cannot have their own type parameters.
func doJSON[T any](ctx context.Context, c *Client, method string, u *url.URL, body any, what string) (T, error) {
	var zero T
	bodyReader, err := encodeBody(what, body)
	if err != nil {
		return zero, err
	}

	req, err := http.NewRequestWithContext(ctx, method, u.String(), bodyReader)
	if err != nil {
		return zero, fmt.Errorf("invoiceapi: build request to %s: %w", what, err)
	}
	if bodyReader != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return zero, fmt.Errorf("invoiceapi: %s: %w", what, err)
	}
	// defer runs when doJSON returns; the body must be closed to give the connection back to the pool.
	defer func() { _ = resp.Body.Close() }()

	// 204 No Content has no body, so there is nothing to decode.
	if resp.StatusCode == http.StatusNoContent {
		return zero, nil
	}

	// Decode before the status check: an error answer also has an envelope, and its message is what we repeat.
	var envelope dto.Response[T]
	decodeErr := json.NewDecoder(resp.Body).Decode(&envelope)
	// 200 for reads and edits, 201 for create.
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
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

// statusError maps an upstream 404/400/409 to a domain error so bff answers 404/400 and not 500.
// The envelope message is best effort: a decode failure leaves it empty.
func statusError(what string, status int, message string) error {
	switch status {
	case http.StatusNotFound:
		return &upstreamError{message: message, sentinel: apperr.ErrNotFound}
	case http.StatusBadRequest:
		return &upstreamError{message: message, sentinel: apperr.ErrInvalid}
	case http.StatusConflict:
		return &upstreamError{message: message, sentinel: apperr.ErrConflict}
	default:
		return fmt.Errorf("invoiceapi: %s: status %d: %s", what, status, message)
	}
}
