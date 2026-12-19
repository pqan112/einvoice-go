-- +goose Up
-- Nullable: users created before Keycloak (commit 26) have no Keycloak account. UNIQUE: one Keycloak user per row.
ALTER TABLE users ADD COLUMN keycloak_id uuid UNIQUE;

-- +goose Down
ALTER TABLE users DROP COLUMN keycloak_id;
