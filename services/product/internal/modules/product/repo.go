package product

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/pqan/einvoice/libs/apperr"
	"github.com/pqan/einvoice/libs/listquery"
	"github.com/pqan/einvoice/libs/productapi"
	"github.com/pqan/einvoice/services/product/internal/db"
)

// uniqueViolation is the Postgres error code for a broken UNIQUE constraint or unique index.
const uniqueViolation = "23505"

type repo struct {
	queries *db.Queries
}

func newRepo(queries *db.Queries) *repo {
	return &repo{queries: queries}
}

// parseID turns the text id into a uuid; a malformed id is apperr.ErrInvalid and never reaches Postgres.
func parseID(id string) (uuid.UUID, error) {
	parsed, err := uuid.Parse(id)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("invalid product id: %w", apperr.ErrInvalid)
	}
	return parsed, nil
}

// mapDBError turns a Postgres error into a domain error: no row (404), duplicate sku (409), anything else unchanged.
// Insert never returns ErrNoRows; Update does when the id is missing or soft-deleted.
func mapDBError(err error, id string) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("product %s: %w", id, apperr.ErrNotFound)
	}
	// errors.As finds a *pgconn.PgError anywhere in the chain and fills pgErr.
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
		return fmt.Errorf("product sku already exists: %w", apperr.ErrConflict)
	}
	return err
}

// Insert stores a product and returns it with the id and timestamps the database set.
func (r *repo) Insert(ctx context.Context, req productapi.CreateProductRequest) (db.Product, error) {
	slog.DebugContext(ctx, "product.repo insert")
	params := db.CreateProductParams{
		Name:        req.Name,
		Description: req.Description,
		Sku:         req.SKU,
		Unit:        req.Unit,
		Price:       req.Price,
		VatRate:     req.VATRate,
	}
	product, err := r.queries.CreateProduct(ctx, params)
	if err != nil {
		mapped := mapDBError(err, "")
		return db.Product{}, fmt.Errorf("insert product: %w", mapped)
	}
	return product, nil
}

// FindByID returns apperr.ErrInvalid for a malformed id and apperr.ErrNotFound for a missing or soft-deleted one.
func (r *repo) FindByID(ctx context.Context, id string) (db.Product, error) {
	slog.DebugContext(ctx, "product.repo find by id")
	productID, err := parseID(id)
	if err != nil {
		return db.Product{}, err
	}

	product, err := r.queries.GetProduct(ctx, productID)
	if err != nil {
		mapped := mapDBError(err, id)
		return db.Product{}, fmt.Errorf("find product %s: %w", id, mapped)
	}
	return product, nil
}

// Update replaces every field of a product that is not soft-deleted.
// apperr.ErrNotFound: no such (or soft-deleted) product; apperr.ErrConflict: the new sku is taken.
func (r *repo) Update(ctx context.Context, id string, req productapi.UpdateProductRequest) (db.Product, error) {
	slog.DebugContext(ctx, "product.repo update")
	productID, err := parseID(id)
	if err != nil {
		return db.Product{}, err
	}

	params := db.UpdateProductParams{
		ID:          productID,
		Name:        req.Name,
		Description: req.Description,
		Sku:         req.SKU,
		Unit:        req.Unit,
		Price:       req.Price,
		VatRate:     req.VATRate,
	}
	product, err := r.queries.UpdateProduct(ctx, params)
	if err != nil {
		mapped := mapDBError(err, id)
		return db.Product{}, fmt.Errorf("update product %s: %w", id, mapped)
	}
	return product, nil
}

// SoftDelete hides a product: it sets deleted_at and keeps the row. A missing or already soft-deleted product is apperr.ErrNotFound.
func (r *repo) SoftDelete(ctx context.Context, id string) error {
	slog.DebugContext(ctx, "product.repo soft delete")
	productID, err := parseID(id)
	if err != nil {
		return err
	}

	rows, err := r.queries.SoftDeleteProduct(ctx, productID)
	if err != nil {
		return fmt.Errorf("soft delete product %s: %w", id, err)
	}
	if rows == 0 {
		return fmt.Errorf("product %s: %w", id, apperr.ErrNotFound)
	}
	return nil
}

// HardDelete removes a product for good, also a soft-deleted one (so it can be purged).
func (r *repo) HardDelete(ctx context.Context, id string) error {
	slog.DebugContext(ctx, "product.repo hard delete")
	productID, err := parseID(id)
	if err != nil {
		return err
	}

	rows, err := r.queries.HardDeleteProduct(ctx, productID)
	if err != nil {
		return fmt.Errorf("hard delete product %s: %w", id, err)
	}
	if rows == 0 {
		return fmt.Errorf("product %s: %w", id, apperr.ErrNotFound)
	}
	return nil
}

// List returns one page of products and the total number matching search.
// Count and page are two separate queries with the same WHERE (count(*) OVER() would lose the total on a page past the end).
func (r *repo) List(ctx context.Context, search string, sort listquery.Sort, skip, limit int64) ([]db.Product, int64, error) {
	slog.DebugContext(ctx, "product.repo list")
	total, err := r.queries.CountProducts(ctx, search)
	if err != nil {
		return nil, 0, fmt.Errorf("count products: %w", err)
	}

	params := db.ListProductsParams{
		Search:    search,
		SortField: sort.Field,
		SortDesc:  sort.Desc,
		RowOffset: skip,
		RowLimit:  limit,
	}
	products, err := r.queries.ListProducts(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("list products: %w", err)
	}
	return products, total, nil
}

// FindByIDs returns the products that exist and are not soft-deleted; other ids are absent from the result.
func (r *repo) FindByIDs(ctx context.Context, ids []string) ([]db.Product, error) {
	slog.DebugContext(ctx, "product.repo find by ids")
	productIDs := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		productID, err := parseID(id)
		if err != nil {
			return nil, err
		}
		productIDs = append(productIDs, productID)
	}

	products, err := r.queries.ListProductsByIDs(ctx, productIDs)
	if err != nil {
		return nil, fmt.Errorf("list products by ids: %w", err)
	}
	return products, nil
}
