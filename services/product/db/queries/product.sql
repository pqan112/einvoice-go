-- name: GetProduct :one
SELECT * FROM products WHERE id = $1 AND deleted_at IS NULL;

-- name: CreateProduct :one
INSERT INTO products (name, description, sku, unit, price, vat_rate)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: UpdateProduct :one
UPDATE products
SET name = $2, description = $3, sku = $4, unit = $5, price = $6, vat_rate = $7, updated_at = now()
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteProduct :execrows
UPDATE products SET deleted_at = now() WHERE id = $1 AND deleted_at IS NULL;

-- Hard delete has no deleted_at filter: it also purges a soft-deleted row.
-- name: HardDeleteProduct :execrows
DELETE FROM products WHERE id = $1;

-- search is a plain substring (strpos), not LIKE, so % and _ need no escaping. Empty search matches all.
-- It is named search, not q: sqlc would turn q into q_ (clash with the Queries receiver).
-- shortcut: full scan, upgrade to a pg_trgm GIN index when the table grows.
-- name: CountProducts :one
SELECT count(*) FROM products
WHERE deleted_at IS NULL
  AND (
    sqlc.arg('search')::text = ''
    OR strpos(lower(name), lower(sqlc.arg('search')::text)) > 0
    OR strpos(lower(sku), lower(sqlc.arg('search')::text)) > 0
  );

-- Dynamic sort without string building: one CASE per allowed column, only the matching one is not NULL.
-- sort_field must match the values in productSortFields (service.go). id is the tie-breaker.
-- shortcut: ORDER BY CASE cannot use an index, upgrade when sorting a big table is slow.
-- name: ListProducts :many
SELECT * FROM products
WHERE deleted_at IS NULL
  AND (
    sqlc.arg('search')::text = ''
    OR strpos(lower(name), lower(sqlc.arg('search')::text)) > 0
    OR strpos(lower(sku), lower(sqlc.arg('search')::text)) > 0
  )
ORDER BY
  CASE WHEN sqlc.arg('sort_field')::text = 'name' AND NOT sqlc.arg('sort_desc')::bool THEN name END ASC,
  CASE WHEN sqlc.arg('sort_field')::text = 'name' AND sqlc.arg('sort_desc')::bool THEN name END DESC,
  CASE WHEN sqlc.arg('sort_field')::text = 'price' AND NOT sqlc.arg('sort_desc')::bool THEN price END ASC,
  CASE WHEN sqlc.arg('sort_field')::text = 'price' AND sqlc.arg('sort_desc')::bool THEN price END DESC,
  CASE WHEN sqlc.arg('sort_field')::text = 'created_at' AND NOT sqlc.arg('sort_desc')::bool THEN created_at END ASC,
  CASE WHEN sqlc.arg('sort_field')::text = 'created_at' AND sqlc.arg('sort_desc')::bool THEN created_at END DESC,
  CASE WHEN NOT sqlc.arg('sort_desc')::bool THEN id END ASC,
  CASE WHEN sqlc.arg('sort_desc')::bool THEN id END DESC
LIMIT sqlc.arg('row_limit')::bigint OFFSET sqlc.arg('row_offset')::bigint;

-- Missing or soft-deleted ids are simply absent from the result.
-- ids is a uuid[]: Postgres compares id with every element (= ANY), and sqlc maps the array to []uuid.UUID.
-- name: ListProductsByIDs :many
SELECT * FROM products WHERE id = ANY(sqlc.arg('ids')::uuid[]) AND deleted_at IS NULL;
