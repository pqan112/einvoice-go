package invoice

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/pqan/einvoice/libs/invoiceapi"
)

// InvoicesPath is the collection path under the API prefix; bff app.go also uses it to route deeper paths to the proxy.
const InvoicesPath = "/invoices"

const (
	invoicePath = InvoicesPath + "/{id}"
	tagInvoices = "invoices"
)

// Register adds every typed-client route as a huma operation; the OpenAPI spec is built from these and the input/output structs.
// api paths are relative to the /api group. Global middleware is set in app.go, not here.
func Register(api huma.API, client *invoiceapi.Client) {
	tags := []string{tagInvoices}

	huma.Register(api, huma.Operation{
		OperationID:   "createInvoice",
		Method:        http.MethodPost,
		Path:          InvoicesPath,
		Summary:       "Create an invoice (status created, amounts computed by the server).",
		Tags:          tags,
		DefaultStatus: http.StatusCreated,
	}, createInvoice(client))

	huma.Register(api, huma.Operation{
		OperationID: "listInvoices",
		Method:      http.MethodGet,
		Path:        InvoicesPath,
		Summary:     "List invoices with pagination, filters, search and sort.",
		Tags:        tags,
	}, listInvoices(client))

	huma.Register(api, huma.Operation{
		OperationID: "getInvoice",
		Method:      http.MethodGet,
		Path:        invoicePath,
		Summary:     "Get one invoice.",
		Tags:        tags,
	}, getInvoice(client))

	huma.Register(api, huma.Operation{
		OperationID: "updateInvoice",
		Method:      http.MethodPut,
		Path:        invoicePath,
		Summary:     "Replace the client and items of a created invoice (amounts recomputed by the server).",
		Tags:        tags,
	}, updateInvoice(client))

	huma.Register(api, huma.Operation{
		OperationID:   "deleteInvoice",
		Method:        http.MethodDelete,
		Path:          invoicePath,
		Summary:       "Delete a created invoice. Soft by default (hidden from get and list); hard=true removes the document.",
		Tags:          tags,
		DefaultStatus: http.StatusNoContent,
	}, deleteInvoice(client))
}
