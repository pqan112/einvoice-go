package product

import (
	"github.com/pqan/einvoice/libs/listquery"
	"github.com/pqan/einvoice/libs/productapi"
)

// MobileProduct is the product shape for the mobile app: only what a list screen needs.
// huma builds the OpenAPI schema from this struct, so a field left out here is also left out of the spec.
// Price is in integer minor units (cents), VATRate is a percent (0..100).
type MobileProduct struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	SKU     string `json:"sku"`
	Unit    string `json:"unit"`
	Price   int64  `json:"price"`
	VATRate int32  `json:"vatRate"`
}

func toMobile(p productapi.Product) MobileProduct {
	return MobileProduct{
		ID:      p.ID,
		Name:    p.Name,
		SKU:     p.SKU,
		Unit:    p.Unit,
		Price:   p.Price,
		VATRate: p.VATRate,
	}
}

// toMobilePage keeps Meta as it is and maps every item.
func toMobilePage(page listquery.Page[productapi.Product]) listquery.Page[MobileProduct] {
	// make (not a nil slice) so an empty page is "items": [] in JSON, not null.
	items := make([]MobileProduct, 0, len(page.Items))
	for _, p := range page.Items {
		items = append(items, toMobile(p))
	}
	return listquery.Page[MobileProduct]{Items: items, Meta: page.Meta}
}
