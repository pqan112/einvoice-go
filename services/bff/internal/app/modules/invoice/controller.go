package invoice

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/dto"
	"github.com/pqan/einvoice/libs/filters"
	"github.com/pqan/einvoice/libs/invoiceapi"
)

// GetInvoice answers GET /api/invoices/{id} by calling invoice through the typed client.
// client.GetInvoice is the method declared on *invoiceapi.Client (libs/invoiceapi); the client already knows invoice's URL.
func GetInvoice(client *invoiceapi.Client, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		inv, err := client.GetInvoice(c.Request.Context(), c.Param("id"))
		if err != nil {
			filters.WriteError(c, logger, err)
			return
		}
		dto.WriteJSON(c, http.StatusOK, inv)
	}
}
