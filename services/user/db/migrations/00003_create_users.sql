-- +goose Up
-- The table is "users", not "user": user is a reserved SQL word.
CREATE TABLE users (
    id         uuid PRIMARY KEY DEFAULT uuidv7(),
    first_name varchar(100) NOT NULL CHECK (first_name <> ''),
    last_name  varchar(100) NOT NULL CHECK (last_name <> ''),
    email      varchar(254) NOT NULL CHECK (email <> ''),
    created_at timestamptz  NOT NULL DEFAULT now(),
    updated_at timestamptz  NOT NULL DEFAULT now()
);

-- Expression index: unique on lower(email), so "A@x.com" and "a@x.com" are the same email.
CREATE UNIQUE INDEX users_email_lower_key ON users (lower(email));

-- Join table: many users <-> many roles. The composite primary key blocks a duplicate pair and also indexes user_id.
-- ON DELETE CASCADE: deleting a user or a role removes its join rows.
CREATE TABLE user_roles (
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role_id uuid NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, role_id)
);

-- Reverse lookup (which users have this role) and the cascade delete from roles.
CREATE INDEX user_roles_role_id_idx ON user_roles (role_id);

-- +goose Down
DROP TABLE user_roles;
DROP TABLE users;
