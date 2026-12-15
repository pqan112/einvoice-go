package product

import (
	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/filters"
	"github.com/pqan/einvoice/libs/productapi"
)

const (
	productsPath = "/products"
	productPath  = "/products/:id"
)

// Register lists every product route. r is the /api group, so paths are relative to it.
// Global middleware is set in app.go, not here.
func Register(r gin.IRoutes, client *productapi.Client) {
	r.POST(productsPath, filters.Wrap(createProduct(client)))
	r.GET(productsPath, filters.Wrap(listProducts(client)))
	r.GET(productPath, filters.Wrap(getProduct(client)))
	r.PUT(productPath, filters.Wrap(updateProduct(client)))
	r.DELETE(productPath, filters.Wrap(deleteProduct(client)))
}
