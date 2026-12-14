package invoice

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/apperr"
	"github.com/pqan/einvoice/libs/dto"
	"github.com/pqan/einvoice/libs/filters"
	"github.com/pqan/einvoice/libs/invoiceapi"
)

// GetInvoice answers GET /api/invoices/{id} by calling invoice through the typed client.
// client.GetInvoice is the method declared on *invoiceapi.Client (libs/invoiceapi); the client already knows invoice's URL.
func GetInvoice(client *invoiceapi.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		inv, err := client.GetInvoice(c.Request.Context(), c.Param("id"))
		if err != nil {
			filters.WriteError(c, err)
			return
		}
		dto.WriteJSON(c, http.StatusOK, inv)
	}
}

// ListInvoices answers GET /api/invoices. bff checks the shape of the query (binding tags);
// invoice still owns the domain rules (sortBy whitelist, date range) and bff repeats its 400 message.
func ListInvoices(client *invoiceapi.Client) gin.HandlerFunc {
	// Closure: keeps client; Gin calls it once per request.
	return func(c *gin.Context) {
		var q invoiceapi.ListQuery
		if err := c.ShouldBindQuery(&q); err != nil {
			// Two %w wrap both errors: errors.Is(bindErr, apperr.ErrInvalid) is true and the validator text stays in the message.
			bindErr := fmt.Errorf("%w: %w", apperr.ErrInvalid, err)
			filters.WriteError(c, bindErr)
			return
		}

		page, err := client.ListInvoices(c.Request.Context(), q)
		if err != nil {
			filters.WriteError(c, err)
			return
		}
		dto.WriteJSON(c, http.StatusOK, page)
	}
}
