package product

import (
	"context"
	"net/http"

	"github.com/pqan/einvoice/libs/dto"
	"github.com/pqan/einvoice/libs/listquery"
	"github.com/pqan/einvoice/libs/productapi"
)

// listProducts answers GET /api/products with the mobile shape.
// It is a closure that keeps client; huma calls the returned function once per request.
// The typed-client error is returned unchanged: filters.UseHuma maps it to the error envelope.
func listProducts(client *productapi.Client) func(context.Context, *listquery.Params) (*dto.Output[listquery.Page[MobileProduct]], error) {
	return func(ctx context.Context, in *listquery.Params) (*dto.Output[listquery.Page[MobileProduct]], error) {
		page, err := client.ListProducts(ctx, *in)
		if err != nil {
			return nil, err
		}
		body := dto.NewResponse(ctx, http.StatusOK, toMobilePage(page))
		return &dto.Output[listquery.Page[MobileProduct]]{Body: body}, nil
	}
}
