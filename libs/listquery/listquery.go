// Package listquery holds the paging and sorting contract shared by every list endpoint.
// It knows nothing about the database: Mongo (invoice) and Postgres (product, user) both use it.
package listquery

import (
	"fmt"

	"github.com/pqan/einvoice/libs/apperr"
)

// Params are the query-string fields every list endpoint accepts.
// "form" is the Gin query-string name, "default=" fills a missing value, "binding" validates it,
// "url" is the name go-querystring uses when the client sends the query.
// The huma tags (query, default, minimum, ...) repeat the same rules for bff and its OpenAPI spec: change both together.
// Page, Limit and SortOrder have no omitempty: they are always sent, so a 0 reaches the server and gets a 400.
type Params struct {
	Page      int    `form:"page,default=1" url:"page" binding:"min=1,max=100000" query:"page" default:"1" minimum:"1" maximum:"100000"`
	Limit     int    `form:"limit,default=20" url:"limit" binding:"min=1,max=100" query:"limit" default:"20" minimum:"1" maximum:"100"`
	SortBy    string `form:"sortBy" url:"sortBy,omitempty" binding:"max=50" query:"sortBy" maxLength:"50"`
	SortOrder string `form:"sortOrder,default=desc" url:"sortOrder" binding:"oneof=asc desc" query:"sortOrder" default:"desc" enum:"asc,desc"`
	Q         string `form:"q" url:"q,omitempty" binding:"max=100" query:"q" maxLength:"100"`
}

// Sort is a resolved sort: a database field name taken from a whitelist, and a direction.
type Sort struct {
	Field string
	Desc  bool
}

// Skip is how many rows come before the requested page. Page is capped at 100000 and Limit at 100, so int64 cannot overflow.
func (p Params) Skip() int64 {
	return int64(p.Page-1) * int64(p.Limit)
}

// ResolveSort maps the API name in SortBy to a database field through the allowed map.
// An empty SortBy uses defaultKey. A name outside the map is apperr.ErrInvalid, so a client never picks a raw field.
func (p Params) ResolveSort(allowed map[string]string, defaultKey string) (Sort, error) {
	key := p.SortBy
	if key == "" {
		key = defaultKey
	}

	field, ok := allowed[key]
	if !ok {
		return Sort{}, fmt.Errorf("sortBy %q not allowed: %w", p.SortBy, apperr.ErrInvalid)
	}
	return Sort{Field: field, Desc: p.SortOrder == "desc"}, nil
}

// Meta describes the returned page.
type Meta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"totalPages"`
}

// Page is one page of items. T is the item type at the call site, for example Page[invoiceapi.Invoice].
type Page[T any] struct {
	Items []T  `json:"items"`
	Meta  Meta `json:"meta"`
}

// NewPage builds the page and computes totalPages (0 when total is 0).
// A nil items becomes an empty slice so JSON shows [] and not null.
func NewPage[T any](items []T, p Params, total int64) Page[T] {
	if items == nil {
		items = []T{}
	}

	limit := int64(p.Limit)
	totalPages := int((total + limit - 1) / limit)
	return Page[T]{
		Items: items,
		Meta:  Meta{Page: p.Page, Limit: p.Limit, Total: total, TotalPages: totalPages},
	}
}
