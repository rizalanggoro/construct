ALTER TABLE users DROP CONSTRAINT IF EXISTS users_workspace_scope_check;
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_check;

UPDATE users SET role = 'superadmin' WHERE role = 'admin';
UPDATE users SET role = 'admin' WHERE role = 'manager';

ALTER TABLE users ADD CONSTRAINT users_role_check CHECK (role IN ('superadmin', 'admin', 'member'));
ALTER TABLE users ADD CONSTRAINT users_workspace_scope_check CHECK (
    (role = 'superadmin' AND workspace_id IS NULL) OR
    (role <> 'superadmin' AND workspace_id IS NOT NULL)
);
