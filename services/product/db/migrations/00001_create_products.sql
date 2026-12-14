-- +goose Up
CREATE TABLE products (
    id          uuid PRIMARY KEY DEFAULT uuidv7(),
    name        varchar(255) NOT NULL,
    description text,
    sku         varchar(100) NOT NULL UNIQUE,
    unit        varchar(50)  NOT NULL,
    price       bigint       NOT NULL DEFAULT 0 CHECK (price >= 0),
    vat_rate    integer      NOT NULL DEFAULT 0 CHECK (vat_rate BETWEEN 0 AND 100),
    created_at  timestamptz  NOT NULL DEFAULT now(),
    updated_at  timestamptz  NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE products;
