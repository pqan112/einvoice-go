package invoice

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/pqan/einvoice/libs/invoiceapi"
)

// invoiceRepo is what the service needs from storage.
type invoiceRepo interface {
	Insert(ctx context.Context, inv *Invoice) error
	FindByID(ctx context.Context, id string) (Invoice, error)
}

type service struct {
	repo   invoiceRepo
	logger *slog.Logger
}

func newService(repo invoiceRepo, logger *slog.Logger) *service {
	return &service{repo: repo, logger: logger.With("component", "invoice.service")}
}

// Create builds the invoice, computes every amount on the server and stores it as "created".
func (s *service) Create(ctx context.Context, req CreateInvoiceRequest) (Invoice, error) {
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

// buildItems computes each line total and the invoice totals; the client total is never trusted.
func (s *service) buildItems(ctx context.Context, reqItems []ItemRequest) ([]Item, int64, int64) {
	items := make([]Item, 0, len(reqItems))
	var totalAmount, vatAmount int64
	for _, in := range reqItems {
		// TODO(commit 22): validate that productId exists (call the product service); NestJS skips this check.
		total := in.UnitPrice * in.Quantity
		if in.Total != 0 && in.Total != total {
			s.logger.DebugContext(ctx, "client total ignored", "productId", in.ProductID)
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
	inv, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return Invoice{}, fmt.Errorf("get invoice: %w", err)
	}
	return inv, nil
}

// vatOf is total * rate / 100 rounded half up, in integers (same formula as NestJS, no float).
func vatOf(total, ratePercent int64) int64 {
	return (total*ratePercent + 50) / 100
}
