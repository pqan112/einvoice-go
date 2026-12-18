-- Creates the `user` service role and database. Idempotent: safe to run again.
-- Runs by itself on an EMPTY postgres volume (mounted in /docker-entrypoint-initdb.d).
-- For an existing volume run `make db-init`. Needs psql: \gexec is a psql command, not SQL.
--
-- Why \gexec: CREATE ROLE / CREATE DATABASE have no IF NOT EXISTS, and a plain DO block cannot run CREATE DATABASE.
-- So a SELECT builds the statement (only when the object is missing) and \gexec runs each result row as SQL.
-- format('%I') quotes an identifier ("user" is a reserved SQL word), format('%L') quotes a string literal.
-- Every input here is a constant; never feed user input to this file.

-- The service role: can log in, nothing else (least privilege).
-- Dev password only. Real environments set a real secret and never commit it.
SELECT format('CREATE ROLE %I LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE PASSWORD %L', 'user_svc', 'user_svc')
WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'user_svc')
\gexec

-- The database is owned by that role, so goose (running as user_svc) can create tables in it.
SELECT format('CREATE DATABASE %I OWNER %I', 'user', 'user_svc')
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'user')
\gexec

-- Only the owner (and superusers) can connect; other roles lose the default CONNECT right.
REVOKE CONNECT ON DATABASE "user" FROM PUBLIC;
