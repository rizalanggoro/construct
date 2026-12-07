-- Normalize role values when 000027 was applied before its rename steps.
-- Safe to run on a fresh database too: by this point 000027 has already
-- renamed roles, and the global admin (NULL workspace) must stay 'admin'.

-- The old scope check still references 'superadmin', so remove it first.
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_workspace_scope_check;

ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_check;

-- Legacy workspace admins from the old role model become managers. The
-- workspace_id guard keeps the global admin (no workspace) as 'admin'.
UPDATE users SET role = 'manager' WHERE role = 'admin' AND workspace_id IS NOT NULL;
UPDATE users SET role = 'admin' WHERE role = 'superadmin';

-- Every non-admin user must belong to a workspace before the check is added.
UPDATE users SET workspace_id = (SELECT MIN(id) FROM workspaces)
WHERE role <> 'admin' AND workspace_id IS NULL;

ALTER TABLE users ADD CONSTRAINT users_role_check CHECK (role IN ('admin', 'manager', 'member'));

ALTER TABLE users ADD CONSTRAINT users_workspace_scope_check CHECK (
    (role = 'admin' AND workspace_id IS NULL) OR
    (role <> 'admin' AND workspace_id IS NOT NULL)
);
