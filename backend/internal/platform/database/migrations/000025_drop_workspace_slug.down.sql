-- Restore the legacy slug column when rolling back.
ALTER TABLE workspaces DROP CONSTRAINT IF EXISTS workspaces_name_key;
ALTER TABLE workspaces ADD COLUMN IF NOT EXISTS slug text;
UPDATE workspaces SET slug = lower(regexp_replace(name, '\s+', '-', 'g'));
ALTER TABLE workspaces ALTER COLUMN slug SET NOT NULL;
ALTER TABLE workspaces ADD CONSTRAINT workspaces_slug_key UNIQUE (slug);
