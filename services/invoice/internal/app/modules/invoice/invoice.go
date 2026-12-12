// Package invoice holds the invoice HTTP routes.
package invoice

import (
	"net/http"

	"github.com/pqan/einvoice/libs/dto"
	"github.com/pqan/einvoice/libs/invoiceapi"
)

// Register adds the invoice routes to mux.
func Register(mux *http.ServeMux) {
	// Stub like NestJS @MessagePattern('get_invoice'); the real lookup comes with the Mongo commit.
	mux.HandleFunc("GET /invoices/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		dto.WriteJSON(w, r, http.StatusOK, invoiceapi.Invoice{ID: id, Data: "Invoice data: " + id})
	})
}
