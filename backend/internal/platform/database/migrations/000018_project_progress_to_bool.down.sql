ALTER TABLE projects ALTER COLUMN progress_ppt DROP DEFAULT;
ALTER TABLE projects ALTER COLUMN progress_ppt TYPE text USING CASE WHEN progress_ppt THEN 'done' ELSE 'pending' END;
ALTER TABLE projects ALTER COLUMN progress_ppt SET DEFAULT 'pending';
ALTER TABLE projects ADD CONSTRAINT projects_progress_ppt_check CHECK (progress_ppt IN ('pending', 'done'));

ALTER TABLE projects ALTER COLUMN progress_drawing DROP DEFAULT;
ALTER TABLE projects ALTER COLUMN progress_drawing TYPE text USING CASE WHEN progress_drawing THEN 'done' ELSE 'pending' END;
ALTER TABLE projects ALTER COLUMN progress_drawing SET DEFAULT 'pending';
ALTER TABLE projects ADD CONSTRAINT projects_progress_drawing_check CHECK (progress_drawing IN ('pending', 'done'));

ALTER TABLE projects ALTER COLUMN progress_rab DROP DEFAULT;
ALTER TABLE projects ALTER COLUMN progress_rab TYPE text USING CASE WHEN progress_rab THEN 'done' ELSE 'pending' END;
ALTER TABLE projects ALTER COLUMN progress_rab SET DEFAULT 'pending';
ALTER TABLE projects ADD CONSTRAINT projects_progress_rab_check CHECK (progress_rab IN ('pending', 'done'));

ALTER TABLE projects ALTER COLUMN progress_vendor DROP DEFAULT;
ALTER TABLE projects ALTER COLUMN progress_vendor TYPE text USING CASE WHEN progress_vendor THEN 'done' ELSE 'pending' END;
ALTER TABLE projects ALTER COLUMN progress_vendor SET DEFAULT 'pending';
ALTER TABLE projects ADD CONSTRAINT projects_progress_vendor_check CHECK (progress_vendor IN ('pending', 'done'));

ALTER TABLE projects ALTER COLUMN progress_spb DROP DEFAULT;
ALTER TABLE projects ALTER COLUMN progress_spb TYPE text USING CASE WHEN progress_spb THEN 'done' ELSE 'pending' END;
ALTER TABLE projects ALTER COLUMN progress_spb SET DEFAULT 'pending';
ALTER TABLE projects ADD CONSTRAINT projects_progress_spb_check CHECK (progress_spb IN ('pending', 'done'));

ALTER TABLE projects ALTER COLUMN progress_pr DROP DEFAULT;
ALTER TABLE projects ALTER COLUMN progress_pr TYPE text USING CASE WHEN progress_pr THEN 'done' ELSE 'pending' END;
ALTER TABLE projects ALTER COLUMN progress_pr SET DEFAULT 'pending';
ALTER TABLE projects ADD CONSTRAINT projects_progress_pr_check CHECK (progress_pr IN ('pending', 'done'));

ALTER TABLE projects ALTER COLUMN progress_ringi DROP DEFAULT;
ALTER TABLE projects ALTER COLUMN progress_ringi TYPE text USING CASE WHEN progress_ringi THEN 'done' ELSE 'pending' END;
ALTER TABLE projects ALTER COLUMN progress_ringi SET DEFAULT 'pending';
ALTER TABLE projects ADD CONSTRAINT projects_progress_ringi_check CHECK (progress_ringi IN ('pending', 'done'));

ALTER TABLE projects ALTER COLUMN progress_po DROP DEFAULT;
ALTER TABLE projects ALTER COLUMN progress_po TYPE text USING CASE WHEN progress_po THEN 'done' ELSE 'pending' END;
ALTER TABLE projects ALTER COLUMN progress_po SET DEFAULT 'pending';
ALTER TABLE projects ADD CONSTRAINT projects_progress_po_check CHECK (progress_po IN ('pending', 'done'));

ALTER TABLE projects ALTER COLUMN progress_construction DROP DEFAULT;
ALTER TABLE projects ALTER COLUMN progress_construction TYPE text USING CASE WHEN progress_construction THEN 'done' ELSE 'pending' END;
ALTER TABLE projects ALTER COLUMN progress_construction SET DEFAULT 'pending';
ALTER TABLE projects ADD CONSTRAINT projects_progress_construction_check CHECK (progress_construction IN ('pending', 'done'));

ALTER TABLE projects ALTER COLUMN progress_bast DROP DEFAULT;
ALTER TABLE projects ALTER COLUMN progress_bast TYPE text USING CASE WHEN progress_bast THEN 'done' ELSE 'pending' END;
ALTER TABLE projects ALTER COLUMN progress_bast SET DEFAULT 'pending';
ALTER TABLE projects ADD CONSTRAINT projects_progress_bast_check CHECK (progress_bast IN ('pending', 'done'));
