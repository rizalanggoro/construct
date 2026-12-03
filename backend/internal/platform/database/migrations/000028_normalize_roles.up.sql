-- Normalize role values when 000027 was applied before its rename steps.
-- Safe to run on a fresh database too (the UPDATEs simply match no rows).

-- The old scope check still references 'superadmin', so remove it first.
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_workspace_scope_check;

ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_check;
UPDATE users SET role = 'manager' WHERE role = 'admin';
UPDATE users SET role = 'admin' WHERE role = 'superadmin';
ALTER TABLE users ADD CONSTRAINT users_role_check CHECK (role IN ('admin', 'manager', 'member'));

ALTER TABLE users ADD CONSTRAINT users_workspace_scope_check CHECK (
    (role = 'admin' AND workspace_id IS NULL) OR
    (role <> 'admin' AND workspace_id IS NOT NULL)
);
