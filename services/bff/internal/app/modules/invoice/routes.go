package invoice

import (
	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/filters"
	"github.com/pqan/einvoice/libs/invoiceapi"
)

const (
	invoicesPath = "/invoices"
	invoicePath  = "/invoices/:id"
)

// Register lists every typed-client route. r is the /api group, so paths are relative to it.
// Global middleware is set in app.go, not here.
func Register(r gin.IRoutes, client *invoiceapi.Client) {
	r.POST(invoicesPath, filters.Wrap(createInvoice(client)))
	r.GET(invoicesPath, filters.Wrap(listInvoices(client)))
	r.GET(invoicePath, filters.Wrap(getInvoice(client)))
	r.PUT(invoicePath, filters.Wrap(editInvoice(client)))
	r.DELETE(invoicePath, filters.Wrap(deleteInvoice(client)))
}
