// Package productapi is the typed client and shared DTOs for the product service.
package productapi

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

// Product is the contract of POST /products and GET /products/{id}. Price is in integer minor units (cents), VATRate is a percent (0..100).
type Product struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description,omitempty"`
	SKU         string    `json:"sku"`
	Unit        string    `json:"unit"`
	Price       int64     `json:"price"`
	VATRate     int32     `json:"vatRate"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// lookupSegment is the path segment of the batch route: POST /products/lookup.
const lookupSegment = "lookup"

// Client calls the product service over HTTP.
type Client struct {
	productsURL *url.URL
	httpClient  *http.Client
}

// New returns a client for the product service at baseURL.
func New(baseURL *url.URL, httpClient *http.Client) *Client {
	// JoinPath drops any trailing "/" of baseURL, so "http://host" and "http://host/" give the same result.
	return &Client{productsURL: baseURL.JoinPath("products"), httpClient: httpClient}
}

// GetProduct fetches one product by id.
// "(c *Client)" is the receiver: it makes GetProduct a method of Client. c holds the product URL and the HTTP client.
func (c *Client) GetProduct(ctx context.Context, id string) (Product, error) {
	// PathEscape keeps an id such as "a/b" inside one path segment.
	productURL := c.productsURL.JoinPath(url.PathEscape(id))
	return httpclient.DoJSON[Product](ctx, c.httpClient, http.MethodGet, productURL, nil, "get product "+id)
}

// GetProducts fetches many products in one call. Missing and soft-deleted ids are absent from the result, never an error.
func (c *Client) GetProducts(ctx context.Context, ids []string) ([]Product, error) {
	lookupURL := c.productsURL.JoinPath(lookupSegment)
	req := LookupRequest{IDs: ids}
	return httpclient.DoJSON[[]Product](ctx, c.httpClient, http.MethodPost, lookupURL, req, "lookup products")
}

// ListProducts fetches one page of products. The query is sent as typed values, never as a raw query string.
func (c *Client) ListProducts(ctx context.Context, q listquery.Params) (listquery.Page[Product], error) {
	values, err := query.Values(q)
	if err != nil {
		return listquery.Page[Product]{}, fmt.Errorf("list products: encode query: %w", err)
	}
	// Copy the URL value: setting RawQuery on the copy leaves c.productsURL untouched.
	listURL := *c.productsURL
	listURL.RawQuery = values.Encode()
	return httpclient.DoJSON[listquery.Page[Product]](ctx, c.httpClient, http.MethodGet, &listURL, nil, "list products")
}

// CreateProduct creates a product from req (sent as the JSON body) and returns it. product answers 201.
func (c *Client) CreateProduct(ctx context.Context, req CreateProductRequest) (Product, error) {
	return httpclient.DoJSON[Product](ctx, c.httpClient, http.MethodPost, c.productsURL, req, "create product")
}

// UpdateProduct replaces every field of a product and returns the updated product. req is sent as the JSON body.
func (c *Client) UpdateProduct(ctx context.Context, id string, req UpdateProductRequest) (Product, error) {
	productURL := c.productsURL.JoinPath(url.PathEscape(id))
	return httpclient.DoJSON[Product](ctx, c.httpClient, http.MethodPut, productURL, req, "update product "+id)
}

// DeleteProduct soft-deletes a product, or removes it for good when hard is true. The product service answers 204 without a body.
func (c *Client) DeleteProduct(ctx context.Context, id string, hard bool) error {
	values, err := query.Values(DeleteQuery{Hard: hard})
	if err != nil {
		return fmt.Errorf("delete product: encode query: %w", err)
	}
	deleteURL := *c.productsURL.JoinPath(url.PathEscape(id))
	deleteURL.RawQuery = values.Encode()
	// struct{} is the empty type: there is no "data" to decode on a 204.
	_, err = httpclient.DoJSON[struct{}](ctx, c.httpClient, http.MethodDelete, &deleteURL, nil, "delete product "+id)
	return err
}
