package invoice

import (
	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/filters"
)

const (
	invoicesPath = "/invoices"
	invoicePath  = "/invoices/:id"
)

// Register lists every invoice route. Global middleware is set in app.go, not here.
func Register(r gin.IRoutes, ctl *Controller) {
	// filters.Wrap(ctl.get) passes a method value (a function bound to ctl, not called here); Wrap turns it into a gin.HandlerFunc.
	r.POST(invoicesPath, filters.Wrap(ctl.create))
	r.GET(invoicesPath, filters.Wrap(ctl.list))
	r.GET(invoicePath, filters.Wrap(ctl.get))
	r.PUT(invoicePath, filters.Wrap(ctl.update))
	r.DELETE(invoicePath, filters.Wrap(ctl.delete))
}
