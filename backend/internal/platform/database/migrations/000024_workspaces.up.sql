-- 000024_workspaces: introduce workspace-level tenancy.
-- Every business row belongs to a workspace; users are members of one or more
-- workspaces with a workspace-scoped role (admin/user). superadmin is global.

CREATE TABLE IF NOT EXISTS workspaces (
    id         bigserial PRIMARY KEY,
    name       text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);
CREATE INDEX IF NOT EXISTS workspaces_deleted_at_idx ON workspaces (deleted_at);

CREATE TABLE IF NOT EXISTS workspace_members (
    id           bigserial PRIMARY KEY,
    workspace_id bigint NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    user_id      bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role         text NOT NULL DEFAULT 'member' CHECK (role IN ('admin', 'member')),
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    deleted_at   timestamptz,
    UNIQUE (workspace_id, user_id)
);
CREATE INDEX IF NOT EXISTS workspace_members_user_id_idx ON workspace_members (user_id);
CREATE INDEX IF NOT EXISTS workspace_members_deleted_at_idx ON workspace_members (deleted_at);

-- The default workspace only exists to adopt data from databases that predate
-- workspaces. A fresh install starts with no workspace; the administrator
-- creates the first one from the UI.
INSERT INTO workspaces (id, name)
SELECT 1, 'PT Construct'
WHERE EXISTS (SELECT 1 FROM users)
   OR EXISTS (SELECT 1 FROM projects)
   OR EXISTS (SELECT 1 FROM schedules)
   OR EXISTS (SELECT 1 FROM unit_prices)
   OR EXISTS (SELECT 1 FROM ahsps)
   OR EXISTS (SELECT 1 FROM volumes)
   OR EXISTS (SELECT 1 FROM rab_items)
   OR EXISTS (SELECT 1 FROM groups)
   OR EXISTS (SELECT 1 FROM project_sections)
   OR EXISTS (SELECT 1 FROM project_plants)
   OR EXISTS (SELECT 1 FROM unit_price_categories)
ON CONFLICT (id) DO NOTHING;

SELECT setval(
    pg_get_serial_sequence('workspaces', 'id'),
    COALESCE((SELECT MAX(id) FROM workspaces), 1),
    (SELECT COUNT(*) > 0 FROM workspaces)
);

-- Roles: superadmin is global; admin/member are workspace-scoped.
-- Normalise existing rows BEFORE re-adding the check constraint, otherwise
-- legacy 'staff' rows violate it and abort the whole migration.
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_check;
UPDATE users SET role = 'superadmin' WHERE lower(email) = 'admin@construct.local';
UPDATE users SET role = 'user' WHERE role <> 'superadmin';
ALTER TABLE users ADD CONSTRAINT users_role_check CHECK (role IN ('superadmin', 'admin', 'user'));

INSERT INTO workspace_members (workspace_id, user_id, role)
SELECT 1, id, CASE WHEN role = 'superadmin' THEN 'admin' ELSE 'member' END
FROM users
WHERE deleted_at IS NULL
ON CONFLICT (workspace_id, user_id) DO NOTHING;

-- Add workspace_id to every business table and backfill with the default workspace.
ALTER TABLE projects               ADD COLUMN IF NOT EXISTS workspace_id bigint;
ALTER TABLE schedules              ADD COLUMN IF NOT EXISTS workspace_id bigint;
ALTER TABLE unit_prices            ADD COLUMN IF NOT EXISTS workspace_id bigint;
ALTER TABLE ahsps                  ADD COLUMN IF NOT EXISTS workspace_id bigint;
ALTER TABLE volumes                ADD COLUMN IF NOT EXISTS workspace_id bigint;
ALTER TABLE rab_items              ADD COLUMN IF NOT EXISTS workspace_id bigint;
ALTER TABLE groups                 ADD COLUMN IF NOT EXISTS workspace_id bigint;
ALTER TABLE project_sections       ADD COLUMN IF NOT EXISTS workspace_id bigint;
ALTER TABLE project_plants         ADD COLUMN IF NOT EXISTS workspace_id bigint;
ALTER TABLE unit_price_categories  ADD COLUMN IF NOT EXISTS workspace_id bigint;

UPDATE projects              SET workspace_id = 1 WHERE workspace_id IS NULL;
UPDATE schedules             SET workspace_id = 1 WHERE workspace_id IS NULL;
UPDATE unit_prices           SET workspace_id = 1 WHERE workspace_id IS NULL;
UPDATE ahsps                 SET workspace_id = 1 WHERE workspace_id IS NULL;
UPDATE volumes               SET workspace_id = 1 WHERE workspace_id IS NULL;
UPDATE rab_items             SET workspace_id = 1 WHERE workspace_id IS NULL;
UPDATE groups                SET workspace_id = 1 WHERE workspace_id IS NULL;
UPDATE project_sections      SET workspace_id = 1 WHERE workspace_id IS NULL;
UPDATE project_plants        SET workspace_id = 1 WHERE workspace_id IS NULL;
UPDATE unit_price_categories SET workspace_id = 1 WHERE workspace_id IS NULL;

ALTER TABLE projects               ALTER COLUMN workspace_id SET NOT NULL;
ALTER TABLE schedules              ALTER COLUMN workspace_id SET NOT NULL;
ALTER TABLE unit_prices            ALTER COLUMN workspace_id SET NOT NULL;
ALTER TABLE ahsps                  ALTER COLUMN workspace_id SET NOT NULL;
ALTER TABLE volumes                ALTER COLUMN workspace_id SET NOT NULL;
ALTER TABLE rab_items              ALTER COLUMN workspace_id SET NOT NULL;
ALTER TABLE groups                 ALTER COLUMN workspace_id SET NOT NULL;
ALTER TABLE project_sections       ALTER COLUMN workspace_id SET NOT NULL;
ALTER TABLE project_plants         ALTER COLUMN workspace_id SET NOT NULL;
ALTER TABLE unit_price_categories  ALTER COLUMN workspace_id SET NOT NULL;

ALTER TABLE projects               ADD CONSTRAINT projects_workspace_id_fkey FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE;
ALTER TABLE schedules              ADD CONSTRAINT schedules_workspace_id_fkey FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE;
ALTER TABLE unit_prices            ADD CONSTRAINT unit_prices_workspace_id_fkey FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE;
ALTER TABLE ahsps                  ADD CONSTRAINT ahsps_workspace_id_fkey FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE;
ALTER TABLE volumes                ADD CONSTRAINT volumes_workspace_id_fkey FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE;
ALTER TABLE rab_items              ADD CONSTRAINT rab_items_workspace_id_fkey FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE;
ALTER TABLE groups                 ADD CONSTRAINT groups_workspace_id_fkey FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE;
ALTER TABLE project_sections       ADD CONSTRAINT project_sections_workspace_id_fkey FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE;
ALTER TABLE project_plants         ADD CONSTRAINT project_plants_workspace_id_fkey FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE;
ALTER TABLE unit_price_categories  ADD CONSTRAINT unit_price_categories_workspace_id_fkey FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE;

CREATE INDEX IF NOT EXISTS projects_workspace_id_idx              ON projects (workspace_id);
CREATE INDEX IF NOT EXISTS schedules_workspace_id_idx             ON schedules (workspace_id);
CREATE INDEX IF NOT EXISTS unit_prices_workspace_id_idx           ON unit_prices (workspace_id);
CREATE INDEX IF NOT EXISTS ahsps_workspace_id_idx                 ON ahsps (workspace_id);
CREATE INDEX IF NOT EXISTS volumes_workspace_id_idx               ON volumes (workspace_id);
CREATE INDEX IF NOT EXISTS rab_items_workspace_id_idx             ON rab_items (workspace_id);
CREATE INDEX IF NOT EXISTS groups_workspace_id_idx                ON groups (workspace_id);
CREATE INDEX IF NOT EXISTS project_sections_workspace_id_idx      ON project_sections (workspace_id);
CREATE INDEX IF NOT EXISTS project_plants_workspace_id_idx        ON project_plants (workspace_id);
CREATE INDEX IF NOT EXISTS unit_price_categories_workspace_id_idx ON unit_price_categories (workspace_id);

-- Drop FKs that depend on the old global unique keys before replacing them.
ALTER TABLE projects DROP CONSTRAINT IF EXISTS projects_section_fkey;
ALTER TABLE projects DROP CONSTRAINT IF EXISTS projects_plant_fkey;
ALTER TABLE unit_prices DROP CONSTRAINT IF EXISTS unit_prices_category_fkey;
-- AHSP item categories are validated per workspace in the service layer; the
-- old global FK is dropped so the category master can become workspace-scoped.
ALTER TABLE ahsp_items DROP CONSTRAINT IF EXISTS ahsp_items_category_fkey;

-- Uniqueness is now per workspace.
DROP INDEX IF EXISTS projects_name_lower_idx;
CREATE UNIQUE INDEX projects_workspace_name_lower_idx ON projects (workspace_id, lower(name)) WHERE deleted_at IS NULL;

ALTER TABLE unit_prices DROP CONSTRAINT IF EXISTS unit_prices_code_key;
DROP INDEX IF EXISTS unit_prices_code_lower_idx;
CREATE UNIQUE INDEX unit_prices_workspace_code_lower_idx ON unit_prices (workspace_id, lower(code)) WHERE deleted_at IS NULL;

ALTER TABLE ahsps DROP CONSTRAINT IF EXISTS ahsps_code_key;
DROP INDEX IF EXISTS ahsps_code_lower_idx;
CREATE UNIQUE INDEX ahsps_workspace_code_lower_idx ON ahsps (workspace_id, lower(code)) WHERE deleted_at IS NULL;

ALTER TABLE groups DROP CONSTRAINT IF EXISTS groups_code_key;
ALTER TABLE groups ADD CONSTRAINT groups_workspace_code_key UNIQUE (workspace_id, code);

ALTER TABLE project_sections DROP CONSTRAINT IF EXISTS project_sections_code_key;
ALTER TABLE project_sections ADD CONSTRAINT project_sections_workspace_code_key UNIQUE (workspace_id, code);

ALTER TABLE project_plants DROP CONSTRAINT IF EXISTS project_plants_code_key;
ALTER TABLE project_plants ADD CONSTRAINT project_plants_workspace_code_key UNIQUE (workspace_id, code);

ALTER TABLE unit_price_categories DROP CONSTRAINT IF EXISTS unit_price_categories_code_key;
ALTER TABLE unit_price_categories ADD CONSTRAINT unit_price_categories_workspace_code_key UNIQUE (workspace_id, code);

-- Lookup FKs must stay inside the same workspace; a composite unique key makes
-- that enforceable at the database level.
ALTER TABLE projects ADD CONSTRAINT projects_section_fkey
    FOREIGN KEY (workspace_id, section) REFERENCES project_sections (workspace_id, code)
    ON UPDATE CASCADE ON DELETE RESTRICT;

ALTER TABLE projects ADD CONSTRAINT projects_plant_fkey
    FOREIGN KEY (workspace_id, plant) REFERENCES project_plants (workspace_id, code)
    ON UPDATE CASCADE ON DELETE RESTRICT;

ALTER TABLE unit_prices ADD CONSTRAINT unit_prices_category_fkey
    FOREIGN KEY (workspace_id, category) REFERENCES unit_price_categories (workspace_id, code)
    ON UPDATE CASCADE ON DELETE RESTRICT;
