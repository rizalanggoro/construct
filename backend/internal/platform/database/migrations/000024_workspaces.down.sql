-- 000024_workspaces: revert workspace tenancy.
ALTER TABLE projects DROP CONSTRAINT IF EXISTS projects_section_fkey;
ALTER TABLE projects DROP CONSTRAINT IF EXISTS projects_plant_fkey;
ALTER TABLE unit_prices DROP CONSTRAINT IF EXISTS unit_prices_category_fkey;

ALTER TABLE projects ADD CONSTRAINT projects_section_fkey
    FOREIGN KEY (section) REFERENCES project_sections (code) ON UPDATE CASCADE ON DELETE RESTRICT;
ALTER TABLE projects ADD CONSTRAINT projects_plant_fkey
    FOREIGN KEY (plant) REFERENCES project_plants (code) ON UPDATE CASCADE ON DELETE RESTRICT;
ALTER TABLE unit_prices ADD CONSTRAINT unit_prices_category_fkey
    FOREIGN KEY (category) REFERENCES unit_price_categories (code) ON UPDATE CASCADE ON DELETE RESTRICT;

ALTER TABLE groups DROP CONSTRAINT IF EXISTS groups_workspace_code_key;
ALTER TABLE groups ADD CONSTRAINT groups_code_key UNIQUE (code);
ALTER TABLE project_sections DROP CONSTRAINT IF EXISTS project_sections_workspace_code_key;
ALTER TABLE project_sections ADD CONSTRAINT project_sections_code_key UNIQUE (code);
ALTER TABLE project_plants DROP CONSTRAINT IF EXISTS project_plants_workspace_code_key;
ALTER TABLE project_plants ADD CONSTRAINT project_plants_code_key UNIQUE (code);
ALTER TABLE unit_price_categories DROP CONSTRAINT IF EXISTS unit_price_categories_workspace_code_key;
ALTER TABLE unit_price_categories ADD CONSTRAINT unit_price_categories_code_key UNIQUE (code);

ALTER TABLE ahsp_items DROP CONSTRAINT IF EXISTS ahsp_items_category_fkey;
ALTER TABLE ahsp_items ADD CONSTRAINT ahsp_items_category_fkey
    FOREIGN KEY (category) REFERENCES unit_price_categories (code)
    ON UPDATE CASCADE ON DELETE RESTRICT;

DROP INDEX IF EXISTS projects_workspace_name_lower_idx;
CREATE UNIQUE INDEX projects_name_lower_idx ON projects (lower(name)) WHERE deleted_at IS NULL;
DROP INDEX IF EXISTS unit_prices_workspace_code_lower_idx;
CREATE UNIQUE INDEX unit_prices_code_lower_idx ON unit_prices (lower(code));
ALTER TABLE unit_prices ADD CONSTRAINT unit_prices_code_key UNIQUE (code);
DROP INDEX IF EXISTS ahsps_workspace_code_lower_idx;
CREATE UNIQUE INDEX ahsps_code_lower_idx ON ahsps (lower(code));
ALTER TABLE ahsps ADD CONSTRAINT ahsps_code_key UNIQUE (code);

ALTER TABLE projects              DROP CONSTRAINT IF EXISTS projects_workspace_id_fkey;
ALTER TABLE schedules             DROP CONSTRAINT IF EXISTS schedules_workspace_id_fkey;
ALTER TABLE unit_prices           DROP CONSTRAINT IF EXISTS unit_prices_workspace_id_fkey;
ALTER TABLE ahsps                 DROP CONSTRAINT IF EXISTS ahsps_workspace_id_fkey;
ALTER TABLE volumes               DROP CONSTRAINT IF EXISTS volumes_workspace_id_fkey;
ALTER TABLE rab_items             DROP CONSTRAINT IF EXISTS rab_items_workspace_id_fkey;
ALTER TABLE groups                DROP CONSTRAINT IF EXISTS groups_workspace_id_fkey;
ALTER TABLE project_sections      DROP CONSTRAINT IF EXISTS project_sections_workspace_id_fkey;
ALTER TABLE project_plants        DROP CONSTRAINT IF EXISTS project_plants_workspace_id_fkey;
ALTER TABLE unit_price_categories DROP CONSTRAINT IF EXISTS unit_price_categories_workspace_id_fkey;

ALTER TABLE projects              DROP COLUMN IF EXISTS workspace_id;
ALTER TABLE schedules             DROP COLUMN IF EXISTS workspace_id;
ALTER TABLE unit_prices           DROP COLUMN IF EXISTS workspace_id;
ALTER TABLE ahsps                 DROP COLUMN IF EXISTS workspace_id;
ALTER TABLE volumes               DROP COLUMN IF EXISTS workspace_id;
ALTER TABLE rab_items             DROP COLUMN IF EXISTS workspace_id;
ALTER TABLE groups                DROP COLUMN IF EXISTS workspace_id;
ALTER TABLE project_sections      DROP COLUMN IF EXISTS workspace_id;
ALTER TABLE project_plants        DROP COLUMN IF EXISTS workspace_id;
ALTER TABLE unit_price_categories DROP COLUMN IF EXISTS workspace_id;

DROP TABLE IF EXISTS workspace_members;
DROP TABLE IF EXISTS workspaces;

ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_check;
ALTER TABLE users ADD CONSTRAINT users_role_check CHECK (role IN ('admin', 'staff'));
UPDATE users SET role = 'admin' WHERE role = 'superadmin';
UPDATE users SET role = 'staff' WHERE role = 'user';
