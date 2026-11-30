-- BOQ items only existed to describe volume work items. Move that data onto
-- volumes so volumes and RAB items no longer depend on a separate BOQ row.

ALTER TABLE volumes
    ADD COLUMN IF NOT EXISTS project_id BIGINT,
    ADD COLUMN IF NOT EXISTS item_group VARCHAR(16) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS ahsp_id BIGINT,
    ADD COLUMN IF NOT EXISTS work_item TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS unit TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS planned_volume NUMERIC(14,4) NOT NULL DEFAULT 0;

UPDATE volumes v
SET project_id     = b.project_id,
    item_group     = b.item_group,
    ahsp_id        = b.ahsp_id,
    work_item      = b.work_item,
    unit           = b.unit,
    planned_volume = b.planned_volume
FROM boq_items b
WHERE b.id = v.boq_item_id;

ALTER TABLE volumes ALTER COLUMN project_id SET NOT NULL;

-- A RAB item takes its volume snapshot from the first take-off row that
-- belonged to its BOQ item. Rows without a take-off simply lose the link.
ALTER TABLE rab_items ADD COLUMN IF NOT EXISTS volume_id BIGINT;

UPDATE rab_items r
SET volume_id = (
    SELECT MIN(v.id)
    FROM volumes v
    WHERE v.boq_item_id = r.boq_item_id
)
WHERE r.boq_item_id IS NOT NULL;

ALTER TABLE volumes DROP CONSTRAINT IF EXISTS volumes_boq_item_id_fkey;
DROP INDEX IF EXISTS volumes_boq_item_id_idx;
ALTER TABLE volumes DROP COLUMN IF EXISTS boq_item_id;

ALTER TABLE volumes
    ADD CONSTRAINT volumes_project_id_fkey
        FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE,
    ADD CONSTRAINT volumes_ahsp_id_fkey
        FOREIGN KEY (ahsp_id) REFERENCES ahsps(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS volumes_project_id_idx ON volumes (project_id);
CREATE INDEX IF NOT EXISTS volumes_ahsp_id_idx ON volumes (ahsp_id);

ALTER TABLE rab_items DROP CONSTRAINT IF EXISTS rab_items_boq_item_id_fkey;
ALTER TABLE rab_items DROP COLUMN IF EXISTS boq_item_id;

ALTER TABLE rab_items
    ADD CONSTRAINT rab_items_volume_id_fkey
        FOREIGN KEY (volume_id) REFERENCES volumes(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS rab_items_volume_id_idx ON rab_items (volume_id);

DROP INDEX IF EXISTS boq_items_project_id_idx;
DROP INDEX IF EXISTS boq_items_deleted_at_idx;
DROP TABLE IF EXISTS boq_items;
