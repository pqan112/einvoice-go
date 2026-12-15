package product

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/pqan/einvoice/libs/listquery"
	"github.com/pqan/einvoice/libs/productapi"
	"github.com/pqan/einvoice/services/product/internal/db"
)

// productRepo is what the service needs from storage. It has more than 3 methods on purpose: it is the layer boundary (mirrors the invoice module) and lets commit 53 fake storage.
type productRepo interface {
	Insert(ctx context.Context, req productapi.CreateProductRequest) (db.Product, error)
	FindByID(ctx context.Context, id string) (db.Product, error)
	Update(ctx context.Context, id string, req productapi.UpdateProductRequest) (db.Product, error)
	SoftDelete(ctx context.Context, id string) error
	HardDelete(ctx context.Context, id string) error
	List(ctx context.Context, search string, sort listquery.Sort, skip, limit int64) ([]db.Product, int64, error)
	FindByIDs(ctx context.Context, ids []string) ([]db.Product, error)
}

type service struct {
	repo productRepo
}

func newService(repo productRepo) *service {
	return &service{repo: repo}
}

// Create stores a new product. A duplicate sku is apperr.ErrConflict (the repo maps the DB error).
func (s *service) Create(ctx context.Context, req productapi.CreateProductRequest) (db.Product, error) {
	slog.DebugContext(ctx, "product.service create")
	product, err := s.repo.Insert(ctx, req)
	if err != nil {
		return db.Product{}, fmt.Errorf("create product: %w", err)
	}
	return product, nil
}

// Get returns one product by id.
func (s *service) Get(ctx context.Context, id string) (db.Product, error) {
	slog.DebugContext(ctx, "product.service get")
	product, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return db.Product{}, fmt.Errorf("get product: %w", err)
	}
	return product, nil
}

// Update replaces every field of a product.
func (s *service) Update(ctx context.Context, id string, req productapi.UpdateProductRequest) (db.Product, error) {
	slog.DebugContext(ctx, "product.service update")
	product, err := s.repo.Update(ctx, id, req)
	if err != nil {
		return db.Product{}, fmt.Errorf("update product: %w", err)
	}
	return product, nil
}

// Delete hides a product (soft) or removes it for good (hard).
func (s *service) Delete(ctx context.Context, id string, hard bool) error {
	slog.DebugContext(ctx, "product.service delete")
	if hard {
		if err := s.repo.HardDelete(ctx, id); err != nil {
			return fmt.Errorf("hard delete product: %w", err)
		}
		return nil
	}
	if err := s.repo.SoftDelete(ctx, id); err != nil {
		return fmt.Errorf("delete product: %w", err)
	}
	return nil
}

// defaultSortKey is the sortBy used when the client sends none.
const defaultSortKey = "createdAt"

// productSortFields maps the sortBy values clients may send to the column names that the CASE in
// db/queries/product.sql (ListProducts) matches. Both places must stay in sync.
var productSortFields = map[string]string{
	defaultSortKey: "created_at",
	"name":         "name",
	"price":        "price",
}

// List returns one page of products after checking the sort key.
func (s *service) List(ctx context.Context, q listquery.Params) (listquery.Page[db.Product], error) {
	slog.DebugContext(ctx, "product.service list")
	sort, err := q.ResolveSort(productSortFields, defaultSortKey)
	if err != nil {
		return listquery.Page[db.Product]{}, fmt.Errorf("list products: %w", err)
	}

	items, total, err := s.repo.List(ctx, q.Q, sort, q.Skip(), int64(q.Limit))
	if err != nil {
		return listquery.Page[db.Product]{}, fmt.Errorf("list products: %w", err)
	}
	return listquery.NewPage(items, q, total), nil
}

// Lookup returns the products that exist among ids; the order is not guaranteed.
func (s *service) Lookup(ctx context.Context, ids []string) ([]db.Product, error) {
	slog.DebugContext(ctx, "product.service lookup")
	products, err := s.repo.FindByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("lookup products: %w", err)
	}
	return products, nil
}
