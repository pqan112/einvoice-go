package invoice

import (
	"context"
	"net/http"

	"github.com/pqan/einvoice/libs/dto"
	"github.com/pqan/einvoice/libs/invoiceapi"
	"github.com/pqan/einvoice/libs/listquery"
)

// Input structs for huma: huma fills a struct from the request and validates it with the huma tags.
// A field named Body is the JSON body; embedded structs add their path/query fields (their fields are promoted).
type (
	updateInput struct {
		invoiceapi.IDParam
		Body invoiceapi.UpdateInvoiceRequest
	}
	createInput struct {
		Body invoiceapi.CreateInvoiceRequest
	}
	deleteInput struct {
		invoiceapi.IDParam
		invoiceapi.DeleteQuery
	}
)

// Every handler returns the typed-client error unchanged: filters.UseHuma maps it to the error envelope.
// Each factory below is a closure that keeps client; huma calls the returned function once per request.

// getInvoice answers GET /api/invoices/{id} by calling invoice through the typed client.
func getInvoice(client *invoiceapi.Client) func(context.Context, *invoiceapi.IDParam) (*dto.Output[invoiceapi.Invoice], error) {
	return func(ctx context.Context, in *invoiceapi.IDParam) (*dto.Output[invoiceapi.Invoice], error) {
		inv, err := client.GetInvoice(ctx, in.ID)
		if err != nil {
			return nil, err
		}
		body := dto.NewResponse(ctx, http.StatusOK, inv)
		return &dto.Output[invoiceapi.Invoice]{Body: body}, nil
	}
}

// listInvoices answers GET /api/invoices. huma checks the shape of the query (huma tags);
// invoice still owns the domain rules (sortBy whitelist, date range) and bff repeats its 400 message.
func listInvoices(client *invoiceapi.Client) func(context.Context, *invoiceapi.ListQuery) (*dto.Output[listquery.Page[invoiceapi.Invoice]], error) {
	return func(ctx context.Context, in *invoiceapi.ListQuery) (*dto.Output[listquery.Page[invoiceapi.Invoice]], error) {
		page, err := client.ListInvoices(ctx, *in)
		if err != nil {
			return nil, err
		}
		body := dto.NewResponse(ctx, http.StatusOK, page)
		return &dto.Output[listquery.Page[invoiceapi.Invoice]]{Body: body}, nil
	}
}

// createInvoice answers POST /api/invoices with 201 (DefaultStatus in routes.go; the envelope repeats it).
// invoice still owns the rules and bff repeats its error message.
func createInvoice(client *invoiceapi.Client) func(context.Context, *createInput) (*dto.Output[invoiceapi.Invoice], error) {
	return func(ctx context.Context, in *createInput) (*dto.Output[invoiceapi.Invoice], error) {
		inv, err := client.CreateInvoice(ctx, in.Body)
		if err != nil {
			return nil, err
		}
		body := dto.NewResponse(ctx, http.StatusCreated, inv)
		return &dto.Output[invoiceapi.Invoice]{Body: body}, nil
	}
}

// updateInvoice answers PUT /api/invoices/{id}.
// invoice owns the rules (only a created invoice can change) and bff repeats its 404/409 message.
func updateInvoice(client *invoiceapi.Client) func(context.Context, *updateInput) (*dto.Output[invoiceapi.Invoice], error) {
	return func(ctx context.Context, in *updateInput) (*dto.Output[invoiceapi.Invoice], error) {
		inv, err := client.UpdateInvoice(ctx, in.ID, in.Body)
		if err != nil {
			return nil, err
		}
		body := dto.NewResponse(ctx, http.StatusOK, inv)
		return &dto.Output[invoiceapi.Invoice]{Body: body}, nil
	}
}

// deleteInvoice answers DELETE /api/invoices/{id}[?hard=true] with 204 and no body.
// *struct{} is an output with no fields, so huma writes only the status (DefaultStatus in routes.go).
func deleteInvoice(client *invoiceapi.Client) func(context.Context, *deleteInput) (*struct{}, error) {
	return func(ctx context.Context, in *deleteInput) (*struct{}, error) {
		if err := client.DeleteInvoice(ctx, in.ID, in.Hard); err != nil {
			return nil, err
		}
		return nil, nil
	}
}
