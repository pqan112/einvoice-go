package invoice

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/pqan/einvoice/libs/apperr"
	"github.com/pqan/einvoice/libs/invoiceapi"
	"github.com/pqan/einvoice/libs/listquery"
)

// invoiceRepo is what the service needs from storage.
type invoiceRepo interface {
	Insert(ctx context.Context, inv *Invoice) error
	FindByID(ctx context.Context, id string) (Invoice, error)
	Update(ctx context.Context, id string, inv Invoice) (Invoice, error)
	SoftDelete(ctx context.Context, id string) error
	HardDelete(ctx context.Context, id string) error
	List(ctx context.Context, filter listFilter, sort listquery.Sort, skip, limit int64) ([]Invoice, int64, error)
}

type service struct {
	repo invoiceRepo
}

func newService(repo invoiceRepo) *service {
	return &service{repo: repo}
}

// Create builds the invoice, computes every amount on the server and stores it as "created".
func (s *service) Create(ctx context.Context, req invoiceapi.CreateInvoiceRequest) (Invoice, error) {
	slog.DebugContext(ctx, "invoice.service create")
	items, totalAmount, vatAmount := s.buildItems(ctx, req.Items)
	// Client(req.Client) is a type conversion: both structs have the same fields, so Go copies one into the other.
	client := Client(req.Client)

	inv := Invoice{
		Client:      client,
		Items:       items,
		TotalAmount: totalAmount,
		VATAmount:   vatAmount,
		Status:      invoiceapi.StatusCreated,
	}
	if err := s.repo.Insert(ctx, &inv); err != nil {
		return Invoice{}, fmt.Errorf("create invoice: %w", err)
	}
	return inv, nil
}

// Edit replaces the client and items of a created invoice; amounts are recomputed on the server.
// The repo refuses (404 / 409) when the invoice is missing, soft-deleted or no longer "created".
func (s *service) Edit(ctx context.Context, id string, req invoiceapi.EditInvoiceRequest) (Invoice, error) {
	slog.DebugContext(ctx, "invoice.service edit")
	items, totalAmount, vatAmount := s.buildItems(ctx, req.Items)
	// Client(req.Client) is a type conversion: same fields, tags are ignored.
	client := Client(req.Client)

	changes := Invoice{Client: client, Items: items, TotalAmount: totalAmount, VATAmount: vatAmount}
	inv, err := s.repo.Update(ctx, id, changes)
	if err != nil {
		return Invoice{}, fmt.Errorf("edit invoice: %w", err)
	}
	return inv, nil
}

// Delete hides a created invoice (soft) or removes it for good (hard).
func (s *service) Delete(ctx context.Context, id string, hard bool) error {
	slog.DebugContext(ctx, "invoice.service delete")
	if hard {
		if err := s.repo.HardDelete(ctx, id); err != nil {
			return fmt.Errorf("hard delete invoice: %w", err)
		}
		return nil
	}
	if err := s.repo.SoftDelete(ctx, id); err != nil {
		return fmt.Errorf("delete invoice: %w", err)
	}
	return nil
}

// buildItems computes each line total and the invoice totals; the client total is never trusted.
func (s *service) buildItems(ctx context.Context, reqItems []invoiceapi.ItemRequest) ([]Item, int64, int64) {
	items := make([]Item, 0, len(reqItems))
	var totalAmount, vatAmount int64
	for _, in := range reqItems {
		// TODO(commit 22): validate that productId exists (call the product service); NestJS skips this check.
		total := in.UnitPrice * in.Quantity
		if in.Total != 0 && in.Total != total {
			slog.DebugContext(ctx, "invoice.service client total ignored", "productId", in.ProductID)
		}

		items = append(items, Item{
			ProductID: in.ProductID,
			Name:      in.Name,
			Quantity:  in.Quantity,
			UnitPrice: in.UnitPrice,
			VATRate:   in.VATRate,
			Total:     total,
		})
		totalAmount += total
		vatAmount += vatOf(total, in.VATRate)
	}
	return items, totalAmount, vatAmount
}

// Get returns one invoice by id.
func (s *service) Get(ctx context.Context, id string) (Invoice, error) {
	slog.DebugContext(ctx, "invoice.service get")
	inv, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return Invoice{}, fmt.Errorf("get invoice: %w", err)
	}
	return inv, nil
}

// invoiceSortFields maps the sortBy values clients may send to the Mongo field names.
var invoiceSortFields = map[string]string{
	"createdAt":   "createdAt",
	"updatedAt":   "updatedAt",
	"totalAmount": "totalAmount",
}

// List returns one page of invoices after checking the sort key and the date range.
func (s *service) List(ctx context.Context, q invoiceapi.ListQuery) (listquery.Page[Invoice], error) {
	slog.DebugContext(ctx, "invoice.service list")
	// Gin binds an empty ?createdTo= to a zero time, not nil, so turn it back into "not sent".
	q.CreatedFrom = optionalTime(q.CreatedFrom)
	q.CreatedTo = optionalTime(q.CreatedTo)
	if err := checkDateRange(q); err != nil {
		return listquery.Page[Invoice]{}, err
	}

	sort, err := q.ResolveSort(invoiceSortFields, "createdAt")
	if err != nil {
		return listquery.Page[Invoice]{}, fmt.Errorf("list invoices: %w", err)
	}

	filter := listFilter{Status: q.Status, Q: q.Q, From: q.CreatedFrom, To: q.CreatedTo}
	items, total, err := s.repo.List(ctx, filter, sort, q.Skip(), int64(q.Limit))
	if err != nil {
		return listquery.Page[Invoice]{}, fmt.Errorf("list invoices: %w", err)
	}
	return listquery.NewPage(items, q.Params, total), nil
}

// optionalTime returns nil for a nil or zero time.
func optionalTime(t *time.Time) *time.Time {
	if t == nil || t.IsZero() {
		return nil
	}
	return t
}

// checkDateRange rejects createdFrom later than createdTo.
func checkDateRange(q invoiceapi.ListQuery) error {
	if q.CreatedFrom == nil || q.CreatedTo == nil {
		return nil
	}
	if q.CreatedFrom.After(*q.CreatedTo) {
		return fmt.Errorf("createdFrom is after createdTo: %w", apperr.ErrInvalid)
	}
	return nil
}

// vatOf is total * rate / 100 rounded half up, in integers (same formula as NestJS, no float).
func vatOf(total, ratePercent int64) int64 {
	return (total*ratePercent + 50) / 100
}
