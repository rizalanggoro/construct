-- Workspace identity is the name alone; the generated slug is no longer stored.
ALTER TABLE workspaces DROP COLUMN IF EXISTS slug;
ALTER TABLE workspaces ADD CONSTRAINT workspaces_name_key UNIQUE (name);
