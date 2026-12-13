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
func GetInvoice(client *invoiceapi.Client, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		inv, err := client.GetInvoice(c.Request.Context(), c.Param("id"))
		if err != nil {
			filters.WriteError(c.Writer, c.Request, logger, err)
			return
		}
		dto.WriteJSON(c.Writer, c.Request, http.StatusOK, inv)
	}
}
