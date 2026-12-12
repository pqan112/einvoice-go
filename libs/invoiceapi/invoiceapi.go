// Package invoiceapi is the typed client and shared DTOs for the invoice service.
package invoiceapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/pqan/einvoice/libs/dto"
)

// Invoice is the stub contract of GET /invoices/{id}; the real invoice replaces it later.
type Invoice struct {
	ID   string `json:"id"`
	Data string `json:"data"`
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
func (c *Client) GetInvoice(ctx context.Context, id string) (Invoice, error) {
	u := c.invoicesURL.JoinPath(url.PathEscape(id))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return Invoice{}, fmt.Errorf("invoiceapi: build request for invoice %s: %w", id, err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Invoice{}, fmt.Errorf("invoiceapi: get invoice %s: %w", id, err)
	}
	defer func() { _ = resp.Body.Close() }()

	var envelope dto.Response[Invoice]
	decodeErr := json.NewDecoder(resp.Body).Decode(&envelope)
	if resp.StatusCode != http.StatusOK {
		// The envelope message is best effort: a decode failure keeps only the status.
		return Invoice{}, fmt.Errorf("invoiceapi: get invoice %s: status %d: %s",
			id, resp.StatusCode, envelope.Message)
	}
	if decodeErr != nil {
		return Invoice{}, fmt.Errorf("invoiceapi: decode invoice %s: %w", id, decodeErr)
	}
	return envelope.Data, nil
}
