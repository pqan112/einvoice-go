package product

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/pqan/einvoice/libs/productapi"
)

const (
	productsPath = "/products"
	tagProducts  = "products"
)

// Register adds the product routes as huma operations. Paths are relative to the /api group.
func Register(api huma.API, client *productapi.Client) {
	huma.Register(api, huma.Operation{
		OperationID: "listProducts",
		Method:      http.MethodGet,
		Path:        productsPath,
		Summary:     "List products for mobile: id, name, sku, unit, price and vatRate only.",
		Tags:        []string{tagProducts},
	}, listProducts(client))
}
