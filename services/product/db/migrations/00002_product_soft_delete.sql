-- +goose Up
-- NULL = not deleted, a time = soft-deleted at that time.
ALTER TABLE products ADD COLUMN deleted_at timestamptz;

-- Postgres named the inline UNIQUE of 00001 products_sku_key. A partial unique index lets a deleted sku be reused.
ALTER TABLE products DROP CONSTRAINT products_sku_key;
CREATE UNIQUE INDEX products_sku_active_key ON products (sku) WHERE deleted_at IS NULL;

-- +goose Down
DROP INDEX products_sku_active_key;
ALTER TABLE products ADD CONSTRAINT products_sku_key UNIQUE (sku);
ALTER TABLE products DROP COLUMN deleted_at;
