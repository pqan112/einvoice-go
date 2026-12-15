// Package invoiceapi is the typed client and shared DTOs for the invoice service.
package invoiceapi

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/google/go-querystring/query"

	"github.com/pqan/einvoice/libs/httpclient"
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
	// Embedded struct (no field name): its fields are promoted, so q.Page means q.Params.Page, and Gin and go-querystring (url tags) flatten them too.
	listquery.Params
	Status Status `form:"status" url:"status,omitempty" binding:"omitempty,oneof=created sent paid" query:"status" enum:"created,sent,paid"`
	// Zero means "not sent" (also for ?createdTo=). Format is RFC3339, e.g. 2026-01-02T15:04:05Z.
	// The layout tag keeps nanoseconds when the client sends the time; omitempty skips a zero time.
	CreatedFrom time.Time `form:"createdFrom" url:"createdFrom,omitempty" query:"createdFrom" layout:"2006-01-02T15:04:05.999999999Z07:00"`
	CreatedTo   time.Time `form:"createdTo" url:"createdTo,omitempty" query:"createdTo" layout:"2006-01-02T15:04:05.999999999Z07:00"`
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
	return httpclient.DoJSON[Invoice](ctx, c.httpClient, http.MethodGet, invoiceURL, nil, "get invoice "+id)
}

// ListInvoices fetches one page of invoices. c is a pointer because one Client is shared and only read. The query is sent as typed values, never as a raw query string.
func (c *Client) ListInvoices(ctx context.Context, q ListQuery) (listquery.Page[Invoice], error) {
	values, err := query.Values(q)
	if err != nil {
		return listquery.Page[Invoice]{}, fmt.Errorf("list invoices: encode query: %w", err)
	}
	// Copy the URL value: setting RawQuery on the copy leaves c.invoicesURL untouched.
	listURL := *c.invoicesURL
	listURL.RawQuery = values.Encode()
	return httpclient.DoJSON[listquery.Page[Invoice]](ctx, c.httpClient, http.MethodGet, &listURL, nil, "list invoices")
}

// CreateInvoice creates an invoice from req (sent as the JSON body) and returns it. invoice answers 201.
func (c *Client) CreateInvoice(ctx context.Context, req CreateInvoiceRequest) (Invoice, error) {
	return httpclient.DoJSON[Invoice](ctx, c.httpClient, http.MethodPost, c.invoicesURL, req, "create invoice")
}

// UpdateInvoice replaces the client and items of a created invoice and returns the updated invoice. req is sent as the JSON body.
func (c *Client) UpdateInvoice(ctx context.Context, id string, req UpdateInvoiceRequest) (Invoice, error) {
	invoiceURL := c.invoicesURL.JoinPath(url.PathEscape(id))
	return httpclient.DoJSON[Invoice](ctx, c.httpClient, http.MethodPut, invoiceURL, req, "update invoice "+id)
}

// DeleteInvoice soft-deletes an invoice, or removes it for good when hard is true. The invoice service answers 204 without a body.
func (c *Client) DeleteInvoice(ctx context.Context, id string, hard bool) error {
	values, err := query.Values(DeleteQuery{Hard: hard})
	if err != nil {
		return fmt.Errorf("delete invoice: encode query: %w", err)
	}
	deleteURL := *c.invoicesURL.JoinPath(url.PathEscape(id))
	deleteURL.RawQuery = values.Encode()
	// struct{} is the empty type: there is no "data" to decode on a 204.
	_, err = httpclient.DoJSON[struct{}](ctx, c.httpClient, http.MethodDelete, &deleteURL, nil, "delete invoice "+id)
	return err
}
