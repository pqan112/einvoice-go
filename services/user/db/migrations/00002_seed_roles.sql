-- +goose Up
-- Reference data (not demo data): the 2 roles and 21 permissions of the NestJS user-access seeder.
INSERT INTO permissions (name) VALUES
    ('invoice.create'), ('invoice.get_by_id'), ('invoice.get_all'), ('invoice.update'), ('invoice.delete'), ('invoice.send'),
    ('user.create'), ('user.get_by_id'), ('user.get_all'), ('user.update'), ('user.delete'),
    ('role.create'), ('role.get_by_id'), ('role.get_all'), ('role.update'), ('role.delete'),
    ('product.create'), ('product.get_by_id'), ('product.get_all'), ('product.update'), ('product.delete')
ON CONFLICT (name) DO NOTHING;

INSERT INTO roles (name, description) VALUES
    ('administrator', 'admin role with all permissions'),
    ('accountant', 'accountant role with user permissions')
ON CONFLICT (name) DO NOTHING;

-- administrator: every permission.
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'administrator'
ON CONFLICT DO NOTHING;

-- accountant: read-only subset (6).
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
JOIN permissions p ON p.name IN (
    'invoice.get_by_id', 'invoice.get_all', 'user.get_by_id', 'role.get_by_id', 'product.get_by_id', 'product.get_all'
)
WHERE r.name = 'accountant'
ON CONFLICT DO NOTHING;

-- +goose Down
-- Deleting the roles cascades to their role_permissions rows.
DELETE FROM roles WHERE name IN ('administrator', 'accountant');
DELETE FROM permissions WHERE name IN (
    'invoice.create', 'invoice.get_by_id', 'invoice.get_all', 'invoice.update', 'invoice.delete', 'invoice.send',
    'user.create', 'user.get_by_id', 'user.get_all', 'user.update', 'user.delete',
    'role.create', 'role.get_by_id', 'role.get_all', 'role.update', 'role.delete',
    'product.create', 'product.get_by_id', 'product.get_all', 'product.update', 'product.delete'
);
