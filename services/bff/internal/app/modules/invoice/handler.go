package invoice

import (
	"log/slog"
	"net/http"

	"github.com/pqan/einvoice/libs/dto"
	"github.com/pqan/einvoice/libs/filters"
	"github.com/pqan/einvoice/libs/invoiceapi"
)

// GetInvoice answers GET /api/invoices/{id} by calling invoice through the typed client.
func GetInvoice(client *invoiceapi.Client, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		inv, err := client.GetInvoice(r.Context(), r.PathValue("id"))
		if err != nil {
			filters.WriteError(w, r, logger, err)
			return
		}
		dto.WriteJSON(w, r, http.StatusOK, inv)
	}
}
