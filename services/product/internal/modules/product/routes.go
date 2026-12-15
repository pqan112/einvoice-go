package product

import (
	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/filters"
)

const (
	productsPath = "/products"
	productPath  = "/products/:id"

	productsLookupPath = "/products/lookup"
)

// Register lists every product route. Global middleware is set in app.go, not here.
func Register(r gin.IRoutes, ctl *Controller) {
	// filters.Wrap(ctl.get) passes a method value (a function bound to ctl, not called here); Wrap turns it into a gin.HandlerFunc.
	r.POST(productsPath, filters.Wrap(ctl.create))
	r.POST(productsLookupPath, filters.Wrap(ctl.lookup))
	r.GET(productsPath, filters.Wrap(ctl.list))
	r.GET(productPath, filters.Wrap(ctl.get))
	r.PUT(productPath, filters.Wrap(ctl.update))
	r.DELETE(productPath, filters.Wrap(ctl.delete))
}
