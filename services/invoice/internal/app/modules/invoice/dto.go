package invoice

import (
	"time"

	"github.com/pqan/einvoice/libs/invoiceapi"
	"github.com/pqan/einvoice/libs/listquery"
)

// CreateInvoiceRequest is the body of POST /invoices. Bounds keep the int64 amount math far from overflow.
type CreateInvoiceRequest struct {
	Client ClientRequest `json:"client" binding:"required"`
	Items  []ItemRequest `json:"items" binding:"required,min=1,max=100,dive"`
}

// ClientRequest is the customer of the new invoice.
type ClientRequest struct {
	Name    string `json:"name" binding:"required"`
	Email   string `json:"email" binding:"required,email"`
	Address string `json:"address" binding:"required"`
}

// ItemRequest is one line of the new invoice.
type ItemRequest struct {
	ProductID string `json:"productId" binding:"required"`
	Name      string `json:"name" binding:"required"`
	Quantity  int64  `json:"quantity" binding:"gt=0,lte=1000000"`
	UnitPrice int64  `json:"unitPrice" binding:"gte=0,lte=1000000000"`
	VATRate   int64  `json:"vatRate" binding:"gte=0,lte=100"`
	// Total is accepted for NestJS compatibility and ignored: the server recomputes it.
	Total int64 `json:"total"`
}

// ListInvoicesQuery is the query string of GET /invoices.
type ListInvoicesQuery struct {
	// Embedded struct (no field name): its fields are promoted, so q.Page means q.Params.Page, and Gin binds them too.
	listquery.Params
	Status invoiceapi.Status `form:"status" binding:"omitempty,oneof=created sent paid"`
	// A pointer means "optional", but Gin binds an empty value (?createdTo=) to a zero time, so the service treats nil and zero as "not sent". Format is RFC3339, e.g. 2026-01-02T15:04:05Z.
	CreatedFrom *time.Time `form:"createdFrom"`
	CreatedTo   *time.Time `form:"createdTo"`
}

// toResponse maps the stored document to the shared JSON contract.
func toResponse(inv Invoice) invoiceapi.Invoice {
	items := make([]invoiceapi.Item, 0, len(inv.Items))
	for _, item := range inv.Items {
		// Type conversion: Item (bson tags) and invoiceapi.Item (json tags) have the same fields; tags are ignored.
		items = append(items, invoiceapi.Item(item))
	}

	// Same kind of conversion as the items above.
	client := invoiceapi.ClientInfo(inv.Client)
	return invoiceapi.Invoice{
		ID:          inv.ID.Hex(),
		Client:      client,
		Items:       items,
		TotalAmount: inv.TotalAmount,
		VATAmount:   inv.VATAmount,
		Status:      inv.Status,
		CreatedAt:   inv.CreatedAt,
		UpdatedAt:   inv.UpdatedAt,
	}
}

// toListResponse maps stored documents to the JSON contract. The result is never nil, so JSON shows [] and not null.
func toListResponse(invoices []Invoice) []invoiceapi.Invoice {
	result := make([]invoiceapi.Invoice, 0, len(invoices))
	for _, inv := range invoices {
		result = append(result, toResponse(inv))
	}
	return result
}
