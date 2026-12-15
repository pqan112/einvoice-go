package product

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/pqan/einvoice/libs/productapi"
)

const (
	productsPath = "/products"
	productPath  = "/products/{id}"
	tagProducts  = "products"
)

// Register adds every product route as a huma operation; the OpenAPI spec is built from these and the input/output structs.
// api paths are relative to the /api group. Global middleware is set in app.go, not here.
func Register(api huma.API, client *productapi.Client) {
	tags := []string{tagProducts}

	huma.Register(api, huma.Operation{
		OperationID:   "createProduct",
		Method:        http.MethodPost,
		Path:          productsPath,
		Summary:       "Create a product. Price is in minor units (cents).",
		Tags:          tags,
		DefaultStatus: http.StatusCreated,
	}, createProduct(client))

	huma.Register(api, huma.Operation{
		OperationID: "listProducts",
		Method:      http.MethodGet,
		Path:        productsPath,
		Summary:     "List products with pagination, search and sort (soft-deleted products are hidden).",
		Tags:        tags,
	}, listProducts(client))

	huma.Register(api, huma.Operation{
		OperationID: "getProduct",
		Method:      http.MethodGet,
		Path:        productPath,
		Summary:     "Get one product.",
		Tags:        tags,
	}, getProduct(client))

	huma.Register(api, huma.Operation{
		OperationID: "updateProduct",
		Method:      http.MethodPut,
		Path:        productPath,
		Summary:     "Replace every field of a product.",
		Tags:        tags,
	}, updateProduct(client))

	huma.Register(api, huma.Operation{
		OperationID:   "deleteProduct",
		Method:        http.MethodDelete,
		Path:          productPath,
		Summary:       "Delete a product. Soft by default (hidden from get and list); hard=true removes the row.",
		Tags:          tags,
		DefaultStatus: http.StatusNoContent,
	}, deleteProduct(client))
}
