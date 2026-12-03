-- 000027_user_workspace: a user belongs to at most one workspace.
-- Global admins have no workspace. Roles are renamed:
-- superadmin -> admin, admin -> manager, member stays member.

ALTER TABLE users ADD COLUMN IF NOT EXISTS workspace_id bigint;

-- Backfill: keep the lowest workspace for users with several memberships.
UPDATE users u
SET workspace_id = (
    SELECT MIN(wm.workspace_id)
    FROM workspace_members wm
    WHERE wm.user_id = u.id AND wm.deleted_at IS NULL
)
WHERE u.role <> 'superadmin';

-- Users without an active membership fall back to the first workspace.
UPDATE users u
SET workspace_id = (SELECT MIN(id) FROM workspaces)
WHERE u.role <> 'superadmin' AND u.workspace_id IS NULL;

UPDATE users SET workspace_id = NULL WHERE role = 'superadmin';

-- Rename roles after the backfill so the checks below use the new values.
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_check;
UPDATE users SET role = 'manager' WHERE role = 'admin';
UPDATE users SET role = 'admin' WHERE role = 'superadmin';
ALTER TABLE users ADD CONSTRAINT users_role_check CHECK (role IN ('admin', 'manager', 'member'));

ALTER TABLE users ADD CONSTRAINT users_workspace_id_fkey
    FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE RESTRICT;
ALTER TABLE users ADD CONSTRAINT users_workspace_scope_check CHECK (
    (role = 'admin' AND workspace_id IS NULL) OR
    (role <> 'admin' AND workspace_id IS NOT NULL)
);
CREATE INDEX IF NOT EXISTS users_workspace_id_idx ON users (workspace_id);

DROP TABLE IF EXISTS workspace_members;
