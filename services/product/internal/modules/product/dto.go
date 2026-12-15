package product

import (
	"github.com/pqan/einvoice/libs/productapi"
	"github.com/pqan/einvoice/services/product/internal/db"
)

// toResponse maps the stored row to the shared JSON contract.
func toResponse(p db.Product) productapi.Product {
	return productapi.Product{
		ID:          p.ID.String(),
		Name:        p.Name,
		Description: p.Description,
		SKU:         p.Sku,
		Unit:        p.Unit,
		Price:       p.Price,
		VATRate:     p.VatRate,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}

// toListResponse maps stored rows to the JSON contract. The result is never nil, so JSON shows [] and not null.
func toListResponse(products []db.Product) []productapi.Product {
	result := make([]productapi.Product, 0, len(products))
	for _, p := range products {
		result = append(result, toResponse(p))
	}
	return result
}
