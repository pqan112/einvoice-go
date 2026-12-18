-- +goose Up
CREATE TABLE roles (
    id          uuid PRIMARY KEY DEFAULT uuidv7(),
    name        varchar(50) NOT NULL UNIQUE CHECK (name <> ''),
    description text,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE permissions (
    id         uuid PRIMARY KEY DEFAULT uuidv7(),
    name       varchar(100) NOT NULL UNIQUE CHECK (name <> ''),
    created_at timestamptz  NOT NULL DEFAULT now()
);

-- Join table: many roles <-> many permissions. The composite primary key blocks a duplicate pair and also indexes role_id.
-- ON DELETE CASCADE: deleting a role or a permission removes its join rows.
CREATE TABLE role_permissions (
    role_id       uuid NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
    permission_id uuid NOT NULL REFERENCES permissions (id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

-- Reverse lookup (which roles have this permission) and the cascade delete from permissions.
CREATE INDEX role_permissions_permission_id_idx ON role_permissions (permission_id);

-- +goose Down
DROP TABLE role_permissions;
DROP TABLE permissions;
DROP TABLE roles;
