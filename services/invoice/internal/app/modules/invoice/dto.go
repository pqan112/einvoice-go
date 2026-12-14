package invoice

import "github.com/pqan/einvoice/libs/invoiceapi"

// toResponse maps the stored document to the shared JSON contract.
func toResponse(inv Invoice) invoiceapi.Invoice {
	items := make([]invoiceapi.Item, 0, len(inv.Items))
	for _, item := range inv.Items {
		// Type conversion: Item (bson tags) and invoiceapi.Item (json tags) have the same fields; tags are ignored.
		items = append(items, invoiceapi.Item(item))
	}

	// Same kind of conversion as the items above.
	client := invoiceapi.ClientInfo(inv.Client)
	// subtotal is the amount before VAT; it is derived, not stored.
	subtotal := inv.TotalAmount - inv.VATAmount
	return invoiceapi.Invoice{
		ID:          inv.ID.Hex(),
		Client:      client,
		Items:       items,
		TotalAmount: inv.TotalAmount,
		Subtotal:    subtotal,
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
