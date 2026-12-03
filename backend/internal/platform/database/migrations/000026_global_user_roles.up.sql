-- Roles are global on users; workspace_members no longer stores a per-tenant role.
-- Drop the old check first so 'member' can be written during normalisation.
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_check;
UPDATE users SET role = 'member' WHERE role = 'user' OR role = 'staff';
ALTER TABLE users ADD CONSTRAINT users_role_check CHECK (role IN ('superadmin', 'admin', 'member'));

ALTER TABLE workspace_members DROP COLUMN IF EXISTS role;
