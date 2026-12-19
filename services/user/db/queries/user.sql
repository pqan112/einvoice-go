-- name: CreateUser :one
INSERT INTO users (first_name, last_name, email, keycloak_id)
VALUES ($1, $2, $3, $4)
RETURNING id;

-- Uses the users_email_lower_key index (same expression: lower(email)).
-- name: UserEmailExists :one
SELECT EXISTS (SELECT 1 FROM users WHERE lower(email) = lower($1));

-- unnest turns the uuid[] into one row per role id. A role id that does not exist breaks the foreign key (23503).
-- name: AddUserRoles :exec
INSERT INTO user_roles (user_id, role_id)
SELECT sqlc.arg('user_id')::uuid, unnest(sqlc.arg('role_ids')::uuid[]);

-- Same role aggregation as role.sql: LEFT JOIN keeps a user with 0 roles, FILTER drops the NULL that row gives,
-- COALESCE turns "no rows" into an empty array, ::uuid[] gives sqlc a concrete type (else it emits interface{}).
-- GROUP BY u.id is valid because id is the primary key of users.
-- name: GetUser :one
SELECT u.id, u.first_name, u.last_name, u.email, u.created_at, u.updated_at,
       COALESCE(array_agg(ur.role_id ORDER BY ur.role_id) FILTER (WHERE ur.role_id IS NOT NULL), '{}')::uuid[] AS roles
FROM users u
LEFT JOIN user_roles ur ON ur.user_id = u.id
WHERE u.id = $1
GROUP BY u.id;

-- search is a plain substring (strpos), not LIKE, so % and _ need no escaping. Empty search matches all.
-- It is named search, not q: sqlc would turn q into q_ (clash with the Queries receiver).
-- shortcut: full scan, upgrade to a pg_trgm GIN index when the table grows.
-- name: CountUsers :one
SELECT count(*) FROM users
WHERE sqlc.arg('search')::text = ''
   OR strpos(lower(first_name), lower(sqlc.arg('search')::text)) > 0
   OR strpos(lower(last_name), lower(sqlc.arg('search')::text)) > 0
   OR strpos(lower(email), lower(sqlc.arg('search')::text)) > 0;

-- Dynamic sort without string building: one CASE per allowed column, only the matching one is not NULL.
-- sort_field must match the values in userSortFields (service.go). id is the tie-breaker.
-- shortcut: ORDER BY CASE cannot use an index, upgrade when sorting a big table is slow.
-- name: ListUsers :many
SELECT u.id, u.first_name, u.last_name, u.email, u.created_at, u.updated_at,
       COALESCE(array_agg(ur.role_id ORDER BY ur.role_id) FILTER (WHERE ur.role_id IS NOT NULL), '{}')::uuid[] AS roles
FROM users u
LEFT JOIN user_roles ur ON ur.user_id = u.id
WHERE sqlc.arg('search')::text = ''
   OR strpos(lower(u.first_name), lower(sqlc.arg('search')::text)) > 0
   OR strpos(lower(u.last_name), lower(sqlc.arg('search')::text)) > 0
   OR strpos(lower(u.email), lower(sqlc.arg('search')::text)) > 0
GROUP BY u.id
ORDER BY
  CASE WHEN sqlc.arg('sort_field')::text = 'created_at' AND NOT sqlc.arg('sort_desc')::bool THEN u.created_at END ASC,
  CASE WHEN sqlc.arg('sort_field')::text = 'created_at' AND sqlc.arg('sort_desc')::bool THEN u.created_at END DESC,
  CASE WHEN sqlc.arg('sort_field')::text = 'email' AND NOT sqlc.arg('sort_desc')::bool THEN u.email END ASC,
  CASE WHEN sqlc.arg('sort_field')::text = 'email' AND sqlc.arg('sort_desc')::bool THEN u.email END DESC,
  CASE WHEN sqlc.arg('sort_field')::text = 'first_name' AND NOT sqlc.arg('sort_desc')::bool THEN u.first_name END ASC,
  CASE WHEN sqlc.arg('sort_field')::text = 'first_name' AND sqlc.arg('sort_desc')::bool THEN u.first_name END DESC,
  CASE WHEN sqlc.arg('sort_field')::text = 'last_name' AND NOT sqlc.arg('sort_desc')::bool THEN u.last_name END ASC,
  CASE WHEN sqlc.arg('sort_field')::text = 'last_name' AND sqlc.arg('sort_desc')::bool THEN u.last_name END DESC,
  CASE WHEN NOT sqlc.arg('sort_desc')::bool THEN u.id END ASC,
  CASE WHEN sqlc.arg('sort_desc')::bool THEN u.id END DESC
LIMIT sqlc.arg('row_limit')::bigint OFFSET sqlc.arg('row_offset')::bigint;
