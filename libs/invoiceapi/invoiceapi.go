// Package invoiceapi is the typed client and shared DTOs for the invoice service.
package invoiceapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/pqan/einvoice/libs/apperr"
	"github.com/pqan/einvoice/libs/dto"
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
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, invoiceURL.String(), nil)
	if err != nil {
		return Invoice{}, fmt.Errorf("invoiceapi: build request for invoice %s: %w", id, err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Invoice{}, fmt.Errorf("invoiceapi: get invoice %s: %w", id, err)
	}
	// defer runs when GetInvoice returns; the body must be closed to give the connection back to the pool.
	defer func() { _ = resp.Body.Close() }()

	// Decode before the status check: an error answer also has an envelope, and its message is what we repeat.
	var envelope dto.Response[Invoice]
	decodeErr := json.NewDecoder(resp.Body).Decode(&envelope)
	if resp.StatusCode != http.StatusOK {
		return Invoice{}, statusError(id, resp.StatusCode, envelope.Message)
	}
	if decodeErr != nil {
		return Invoice{}, fmt.Errorf("invoiceapi: decode invoice %s: %w", id, decodeErr)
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
func statusError(id string, status int, message string) error {
	switch status {
	case http.StatusNotFound:
		return &upstreamError{message: message, sentinel: apperr.ErrNotFound}
	case http.StatusBadRequest:
		return &upstreamError{message: message, sentinel: apperr.ErrInvalid}
	default:
		return fmt.Errorf("invoiceapi: get invoice %s: status %d: %s", id, status, message)
	}
}
