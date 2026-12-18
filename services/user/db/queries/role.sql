-- One query per read: LEFT JOIN keeps a role with 0 permissions, FILTER drops the NULL that row would give,
-- COALESCE turns "no rows" into an empty array, ::text[] gives sqlc a concrete type (else it emits interface{}).
-- GROUP BY r.id is valid because id is the primary key of roles.
-- name: ListRoles :many
SELECT r.id, r.name, r.description, r.created_at, r.updated_at,
       COALESCE(array_agg(p.name ORDER BY p.name) FILTER (WHERE p.name IS NOT NULL), '{}')::text[] AS permissions
FROM roles r
LEFT JOIN role_permissions rp ON rp.role_id = r.id
LEFT JOIN permissions p ON p.id = rp.permission_id
GROUP BY r.id
ORDER BY r.name;

-- name: GetRole :one
SELECT r.id, r.name, r.description, r.created_at, r.updated_at,
       COALESCE(array_agg(p.name ORDER BY p.name) FILTER (WHERE p.name IS NOT NULL), '{}')::text[] AS permissions
FROM roles r
LEFT JOIN role_permissions rp ON rp.role_id = r.id
LEFT JOIN permissions p ON p.id = rp.permission_id
WHERE r.id = $1
GROUP BY r.id;
