CREATE TABLE IF NOT EXISTS roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL UNIQUE,
    description TEXT DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS permissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL UNIQUE,
    description TEXT DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS user_roles (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, role_id)
);

CREATE TABLE IF NOT EXISTS role_permissions (
    role_id UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    permission_id UUID NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

-- Seed default roles and permissions
INSERT INTO roles (id, name, description) VALUES 
    (gen_random_uuid(), 'super-admin', 'Full system access'),
    (gen_random_uuid(), 'admin', 'Administrative access'),
    (gen_random_uuid(), 'user', 'Standard user access')
ON CONFLICT (name) DO NOTHING;

INSERT INTO permissions (id, name, description) VALUES
    (gen_random_uuid(), 'users.view', 'View users'),
    (gen_random_uuid(), 'users.create', 'Create users'),
    (gen_random_uuid(), 'users.edit', 'Edit users'),
    (gen_random_uuid(), 'users.delete', 'Delete users'),
    (gen_random_uuid(), 'roles.view', 'View roles'),
    (gen_random_uuid(), 'roles.create', 'Create roles'),
    (gen_random_uuid(), 'roles.edit', 'Edit roles'),
    (gen_random_uuid(), 'roles.delete', 'Delete roles'),
    (gen_random_uuid(), 'permissions.view', 'View permissions'),
    (gen_random_uuid(), 'permissions.create', 'Create permissions'),
    (gen_random_uuid(), 'permissions.edit', 'Edit permissions'),
    (gen_random_uuid(), 'permissions.delete', 'Delete permissions'),
    (gen_random_uuid(), 'company.view', 'View company profile'),
    (gen_random_uuid(), 'company.edit', 'Edit company profile'),
    (gen_random_uuid(), 'dashboard.access', 'Access dashboard')
ON CONFLICT (name) DO NOTHING;

-- Assign all permissions to admin role
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p WHERE r.name = 'admin'
ON CONFLICT DO NOTHING;
