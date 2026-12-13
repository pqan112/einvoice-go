// Package invoice holds the invoice HTTP routes.
package invoice

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/dto"
	"github.com/pqan/einvoice/libs/invoiceapi"
)

// Register adds the invoice routes to r.
func Register(r gin.IRoutes) {
	// Stub like NestJS @MessagePattern('get_invoice'); the real lookup comes with the Mongo commit.
	r.GET("/invoices/:id", func(c *gin.Context) {
		id := c.Param("id")
		dto.WriteJSON(c.Writer, c.Request, http.StatusOK, invoiceapi.Invoice{ID: id, Data: "Invoice data: " + id})
	})
}
