package product

import (
	"context"
	"net/http"

	"github.com/pqan/einvoice/libs/dto"
	"github.com/pqan/einvoice/libs/listquery"
	"github.com/pqan/einvoice/libs/productapi"
)

// Input structs for huma: huma fills a struct from the request and validates it with the huma tags.
// A field named Body is the JSON body; embedded structs add their path/query fields (their fields are promoted).
type (
	createInput struct {
		Body productapi.CreateProductRequest
	}
	updateInput struct {
		productapi.IDParam
		Body productapi.UpdateProductRequest
	}
	deleteInput struct {
		productapi.IDParam
		productapi.DeleteQuery
	}
)

// Every handler returns the typed-client error unchanged: filters.UseHuma maps it to the error envelope.
// Each factory below is a closure that keeps client; huma calls the returned function once per request.

// createProduct answers POST /api/products with 201 (DefaultStatus in routes.go; the envelope repeats it).
// product still owns the rules (unique sku) and bff repeats its error message.
func createProduct(client *productapi.Client) func(context.Context, *createInput) (*dto.Output[productapi.Product], error) {
	return func(ctx context.Context, in *createInput) (*dto.Output[productapi.Product], error) {
		product, err := client.CreateProduct(ctx, in.Body)
		if err != nil {
			return nil, err
		}
		body := dto.NewResponse(ctx, http.StatusCreated, product)
		return &dto.Output[productapi.Product]{Body: body}, nil
	}
}

// listProducts answers GET /api/products. product still owns the sortBy whitelist and bff repeats its 400 message.
func listProducts(client *productapi.Client) func(context.Context, *listquery.Params) (*dto.Output[listquery.Page[productapi.Product]], error) {
	return func(ctx context.Context, in *listquery.Params) (*dto.Output[listquery.Page[productapi.Product]], error) {
		page, err := client.ListProducts(ctx, *in)
		if err != nil {
			return nil, err
		}
		body := dto.NewResponse(ctx, http.StatusOK, page)
		return &dto.Output[listquery.Page[productapi.Product]]{Body: body}, nil
	}
}

// getProduct answers GET /api/products/{id} by calling product through the typed client.
func getProduct(client *productapi.Client) func(context.Context, *productapi.IDParam) (*dto.Output[productapi.Product], error) {
	return func(ctx context.Context, in *productapi.IDParam) (*dto.Output[productapi.Product], error) {
		product, err := client.GetProduct(ctx, in.ID)
		if err != nil {
			return nil, err
		}
		body := dto.NewResponse(ctx, http.StatusOK, product)
		return &dto.Output[productapi.Product]{Body: body}, nil
	}
}

// updateProduct answers PUT /api/products/{id}.
// product owns the rules (404 for a missing product, 409 for a taken sku) and bff repeats its message.
func updateProduct(client *productapi.Client) func(context.Context, *updateInput) (*dto.Output[productapi.Product], error) {
	return func(ctx context.Context, in *updateInput) (*dto.Output[productapi.Product], error) {
		product, err := client.UpdateProduct(ctx, in.ID, in.Body)
		if err != nil {
			return nil, err
		}
		body := dto.NewResponse(ctx, http.StatusOK, product)
		return &dto.Output[productapi.Product]{Body: body}, nil
	}
}

// deleteProduct answers DELETE /api/products/{id}[?hard=true] with 204 and no body.
// *struct{} is an output with no fields, so huma writes only the status (DefaultStatus in routes.go).
func deleteProduct(client *productapi.Client) func(context.Context, *deleteInput) (*struct{}, error) {
	return func(ctx context.Context, in *deleteInput) (*struct{}, error) {
		if err := client.DeleteProduct(ctx, in.ID, in.Hard); err != nil {
			return nil, err
		}
		return nil, nil
	}
}
