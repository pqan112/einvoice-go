-- Creates the service roles and databases (`user`, `product`, `keycloak`). Idempotent: safe to run again.
-- Runs by itself on an EMPTY postgres volume (mounted in /docker-entrypoint-initdb.d).
-- For an existing volume run `make db-init`. Needs psql: \gexec is a psql command, not SQL.
--
-- Why \gexec: CREATE ROLE / CREATE DATABASE have no IF NOT EXISTS, and a plain DO block cannot run CREATE DATABASE.
-- So a SELECT builds the statement (only when the object is missing) and \gexec runs each result row as SQL.
-- format('%I') quotes an identifier ("user" is a reserved SQL word), format('%L') quotes a string literal.
-- Every input here is a constant; never feed user input to this file.

-- Each service role: can log in, nothing else (least privilege).
-- Dev password only. Real environments set a real secret and never commit it.
SELECT format('CREATE ROLE %I LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE PASSWORD %L', 'user_app', 'postgres')
WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'user_app')
\gexec

SELECT format('CREATE ROLE %I LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE PASSWORD %L', 'product_app', 'postgres')
WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'product_app')
\gexec

SELECT format('CREATE ROLE %I LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE PASSWORD %L', 'keycloak_app', 'postgres')
WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'keycloak_app')
\gexec

-- Each database is owned by its role, so goose (running as that role) can create tables in it.
SELECT format('CREATE DATABASE %I OWNER %I', 'user', 'user_app')
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'user')
\gexec

SELECT format('CREATE DATABASE %I OWNER %I', 'product', 'product_app')
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'product')
\gexec

SELECT format('CREATE DATABASE %I OWNER %I', 'keycloak', 'keycloak_app')
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'keycloak')
\gexec

-- Only the owner (and superusers) can connect; other roles lose the default CONNECT right.
REVOKE CONNECT ON DATABASE "user" FROM PUBLIC;
REVOKE CONNECT ON DATABASE "product" FROM PUBLIC;
REVOKE CONNECT ON DATABASE "keycloak" FROM PUBLIC;
