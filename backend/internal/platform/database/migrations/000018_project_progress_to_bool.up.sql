ALTER TABLE projects DROP CONSTRAINT IF EXISTS projects_progress_ppt_check;
ALTER TABLE projects DROP CONSTRAINT IF EXISTS projects_progress_drawing_check;
ALTER TABLE projects DROP CONSTRAINT IF EXISTS projects_progress_rab_check;
ALTER TABLE projects DROP CONSTRAINT IF EXISTS projects_progress_vendor_check;
ALTER TABLE projects DROP CONSTRAINT IF EXISTS projects_progress_spb_check;
ALTER TABLE projects DROP CONSTRAINT IF EXISTS projects_progress_pr_check;
ALTER TABLE projects DROP CONSTRAINT IF EXISTS projects_progress_ringi_check;
ALTER TABLE projects DROP CONSTRAINT IF EXISTS projects_progress_po_check;
ALTER TABLE projects DROP CONSTRAINT IF EXISTS projects_progress_construction_check;
ALTER TABLE projects DROP CONSTRAINT IF EXISTS projects_progress_bast_check;

ALTER TABLE projects ALTER COLUMN progress_ppt DROP DEFAULT;
ALTER TABLE projects ALTER COLUMN progress_ppt TYPE boolean USING progress_ppt = 'done';
ALTER TABLE projects ALTER COLUMN progress_ppt SET DEFAULT false;

ALTER TABLE projects ALTER COLUMN progress_drawing DROP DEFAULT;
ALTER TABLE projects ALTER COLUMN progress_drawing TYPE boolean USING progress_drawing = 'done';
ALTER TABLE projects ALTER COLUMN progress_drawing SET DEFAULT false;

ALTER TABLE projects ALTER COLUMN progress_rab DROP DEFAULT;
ALTER TABLE projects ALTER COLUMN progress_rab TYPE boolean USING progress_rab = 'done';
ALTER TABLE projects ALTER COLUMN progress_rab SET DEFAULT false;

ALTER TABLE projects ALTER COLUMN progress_vendor DROP DEFAULT;
ALTER TABLE projects ALTER COLUMN progress_vendor TYPE boolean USING progress_vendor = 'done';
ALTER TABLE projects ALTER COLUMN progress_vendor SET DEFAULT false;

ALTER TABLE projects ALTER COLUMN progress_spb DROP DEFAULT;
ALTER TABLE projects ALTER COLUMN progress_spb TYPE boolean USING progress_spb = 'done';
ALTER TABLE projects ALTER COLUMN progress_spb SET DEFAULT false;

ALTER TABLE projects ALTER COLUMN progress_pr DROP DEFAULT;
ALTER TABLE projects ALTER COLUMN progress_pr TYPE boolean USING progress_pr = 'done';
ALTER TABLE projects ALTER COLUMN progress_pr SET DEFAULT false;

ALTER TABLE projects ALTER COLUMN progress_ringi DROP DEFAULT;
ALTER TABLE projects ALTER COLUMN progress_ringi TYPE boolean USING progress_ringi = 'done';
ALTER TABLE projects ALTER COLUMN progress_ringi SET DEFAULT false;

ALTER TABLE projects ALTER COLUMN progress_po DROP DEFAULT;
ALTER TABLE projects ALTER COLUMN progress_po TYPE boolean USING progress_po = 'done';
ALTER TABLE projects ALTER COLUMN progress_po SET DEFAULT false;

ALTER TABLE projects ALTER COLUMN progress_construction DROP DEFAULT;
ALTER TABLE projects ALTER COLUMN progress_construction TYPE boolean USING progress_construction = 'done';
ALTER TABLE projects ALTER COLUMN progress_construction SET DEFAULT false;

ALTER TABLE projects ALTER COLUMN progress_bast DROP DEFAULT;
ALTER TABLE projects ALTER COLUMN progress_bast TYPE boolean USING progress_bast = 'done';
ALTER TABLE projects ALTER COLUMN progress_bast SET DEFAULT false;
