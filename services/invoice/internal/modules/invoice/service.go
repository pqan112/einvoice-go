package invoice

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/pqan/einvoice/libs/apperr"
	"github.com/pqan/einvoice/libs/invoiceapi"
	"github.com/pqan/einvoice/libs/listquery"
	"github.com/pqan/einvoice/libs/productapi"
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

// productReader is what the service needs from the product service. *productapi.Client satisfies it
// without an "implements": it has a method with the same name and signature.
type productReader interface {
	GetProducts(ctx context.Context, ids []string) ([]productapi.Product, error)
}

type service struct {
	repo     invoiceRepo
	products productReader
}

func newService(repo invoiceRepo, products productReader) *service {
	return &service{repo: repo, products: products}
}

// checkProducts rejects the first item whose productId is not a live product (one batch call for all items).
// shortcut: product down, 5xx or timeout gives 500; add an apperr.ErrUnavailable -> 503 when callers retry.
func (s *service) checkProducts(ctx context.Context, items []invoiceapi.ItemRequest) error {
	// Product returns lowercase uuids but the binding accepts uppercase, so every id is lowercased before comparing.
	seen := make(map[string]bool, len(items))
	ids := make([]string, 0, len(items))
	for _, item := range items {
		id := strings.ToLower(item.ProductID)
		if seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}

	products, err := s.products.GetProducts(ctx, ids)
	if err != nil {
		// %v, not %w: an upstream 404/400/409 must not become invoice's own status; an upstream failure is a 500.
		return fmt.Errorf("check products: %v", err) //nolint:errorlint // deliberate %v, see above
	}
	found := make(map[string]bool, len(products))
	for _, p := range products {
		found[p.ID] = true
	}

	for i, item := range items {
		if !found[strings.ToLower(item.ProductID)] {
			// Do not wrap an upstream error with %w here: an upstream not-found would turn this 400 into a 404.
			return fmt.Errorf("items[%d].productId %s: product not found: %w", i, item.ProductID, apperr.ErrInvalid)
		}
	}
	return nil
}

// Create builds the invoice, computes every amount on the server and stores it as "created".
func (s *service) Create(ctx context.Context, req invoiceapi.CreateInvoiceRequest) (Invoice, error) {
	slog.DebugContext(ctx, "invoice.service create")
	if err := s.checkProducts(ctx, req.Items); err != nil {
		return Invoice{}, err
	}
	items, totalAmount, vatAmount := calcAmounts(req.Items)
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

// Update replaces the client and items of a created invoice; amounts are recomputed on the server.
// The repo refuses (404 / 409) when the invoice is missing, soft-deleted or no longer "created".
func (s *service) Update(ctx context.Context, id string, req invoiceapi.UpdateInvoiceRequest) (Invoice, error) {
	slog.DebugContext(ctx, "invoice.service update")
	if err := s.checkProducts(ctx, req.Items); err != nil {
		return Invoice{}, err
	}
	items, totalAmount, vatAmount := calcAmounts(req.Items)
	// Client(req.Client) is a type conversion: same fields, tags are ignored.
	client := Client(req.Client)

	changes := Invoice{Client: client, Items: items, TotalAmount: totalAmount, VATAmount: vatAmount}
	inv, err := s.repo.Update(ctx, id, changes)
	if err != nil {
		return Invoice{}, fmt.Errorf("update invoice: %w", err)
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

// Get returns one invoice by id.
func (s *service) Get(ctx context.Context, id string) (Invoice, error) {
	slog.DebugContext(ctx, "invoice.service get")
	inv, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return Invoice{}, fmt.Errorf("get invoice: %w", err)
	}
	return inv, nil
}

// defaultSortKey is the sortBy used when the client sends none.
const defaultSortKey = "createdAt"

// invoiceSortFields maps the sortBy values clients may send to the Mongo field names.
var invoiceSortFields = map[string]string{
	defaultSortKey: "createdAt",
	"updatedAt":    "updatedAt",
	"totalAmount":  "totalAmount",
}

// List returns one page of invoices after checking the sort key and the date range.
func (s *service) List(ctx context.Context, q invoiceapi.ListQuery) (listquery.Page[Invoice], error) {
	slog.DebugContext(ctx, "invoice.service list")
	// A zero time (also from an empty ?createdTo=) means "not sent": the filter wants nil.
	from := optionalTime(q.CreatedFrom)
	to := optionalTime(q.CreatedTo)
	if err := checkDateRange(from, to); err != nil {
		return listquery.Page[Invoice]{}, err
	}

	sort, err := q.ResolveSort(invoiceSortFields, defaultSortKey)
	if err != nil {
		return listquery.Page[Invoice]{}, fmt.Errorf("list invoices: %w", err)
	}

	filter := listFilter{Status: q.Status, Q: q.Q, From: from, To: to}
	items, total, err := s.repo.List(ctx, filter, sort, q.Skip(), int64(q.Limit))
	if err != nil {
		return listquery.Page[Invoice]{}, fmt.Errorf("list invoices: %w", err)
	}
	return listquery.NewPage(items, q.Params, total), nil
}

// optionalTime returns nil for a zero time.
func optionalTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

// checkDateRange rejects createdFrom later than createdTo.
func checkDateRange(from, to *time.Time) error {
	if from == nil || to == nil {
		return nil
	}
	if from.After(*to) {
		return fmt.Errorf("createdFrom is after createdTo: %w", apperr.ErrInvalid)
	}
	return nil
}

// calcAmounts computes every amount in integer minor units; the client total is never trusted.
// VAT is rounded half up per unit first, so total / quantity is an exact integer (Stripe unit_amount).
// Example: unitPrice 1000, vatRate 10 -> unitVat 100, unitGross 1100; quantity 3 -> total 3300, lineVat 300.
// It returns the items, totalAmount (sum of gross lines, what the client pays) and vatAmount.
func calcAmounts(reqItems []invoiceapi.ItemRequest) ([]Item, int64, int64) {
	items := make([]Item, 0, len(reqItems))
	var totalAmount, vatAmount int64
	for _, in := range reqItems {
		unitVat := unitVatOf(in.UnitPrice, in.VATRate)
		unitGross := in.UnitPrice + unitVat
		lineTotal := unitGross * in.Quantity
		lineVat := unitVat * in.Quantity

		items = append(items, Item{
			ProductID: in.ProductID,
			Name:      in.Name,
			Quantity:  in.Quantity,
			UnitPrice: in.UnitPrice,
			VATRate:   in.VATRate,
			Total:     lineTotal,
		})
		totalAmount += lineTotal
		vatAmount += lineVat
	}
	return items, totalAmount, vatAmount
}

// unitVatOf returns unitPrice (cents) * vatRate (percent) / 100, rounded half up (DivRound rounds a tie away from 0).
// IntPart cannot overflow: the request bounds keep unitPrice*vatRate <= 1e11.
func unitVatOf(unitPrice, vatRate int64) int64 {
	price := decimal.NewFromInt(unitPrice)
	rate := decimal.NewFromInt(vatRate)
	percentBase := decimal.NewFromInt(100)

	vat := price.Mul(rate).DivRound(percentBase, 0)
	return vat.IntPart()
}
