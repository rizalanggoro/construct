-- Recreate membership rows from users.workspace_id.
CREATE TABLE IF NOT EXISTS workspace_members (
    id           bigserial PRIMARY KEY,
    workspace_id bigint NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    user_id      bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    deleted_at   timestamptz,
    UNIQUE (workspace_id, user_id)
);
CREATE INDEX IF NOT EXISTS workspace_members_user_id_idx ON workspace_members (user_id);
CREATE INDEX IF NOT EXISTS workspace_members_deleted_at_idx ON workspace_members (deleted_at);

INSERT INTO workspace_members (workspace_id, user_id)
SELECT workspace_id, id FROM users WHERE workspace_id IS NOT NULL;

ALTER TABLE users DROP CONSTRAINT IF EXISTS users_workspace_scope_check;
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_check;
UPDATE users SET role = 'superadmin' WHERE role = 'admin';
UPDATE users SET role = 'admin' WHERE role = 'manager';
ALTER TABLE users ADD CONSTRAINT users_role_check CHECK (role IN ('superadmin', 'admin', 'member'));

ALTER TABLE users DROP CONSTRAINT IF EXISTS users_workspace_id_fkey;
ALTER TABLE users DROP COLUMN IF EXISTS workspace_id;
