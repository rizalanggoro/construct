-- Restore BOQ items by grouping the denormalized volume metadata. Rows that
-- share project/group/work item/unit/planned volume map back to one BOQ item.

CREATE TABLE IF NOT EXISTS boq_items (
    id BIGSERIAL PRIMARY KEY,
    project_id BIGINT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    ahsp_id BIGINT REFERENCES ahsps(id) ON DELETE SET NULL,
    item_group VARCHAR(16) NOT NULL DEFAULT '',
    work_item TEXT NOT NULL,
    unit TEXT NOT NULL,
    planned_volume NUMERIC(14,4) NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS boq_items_project_id_idx ON boq_items (project_id);
CREATE INDEX IF NOT EXISTS boq_items_deleted_at_idx ON boq_items (deleted_at);

ALTER TABLE volumes ADD COLUMN IF NOT EXISTS boq_item_id BIGINT;
ALTER TABLE rab_items ADD COLUMN IF NOT EXISTS boq_item_id BIGINT;

INSERT INTO boq_items (
    project_id, ahsp_id, item_group, work_item, unit, planned_volume,
    created_at, updated_at, deleted_at
)
SELECT
    project_id,
    ahsp_id,
    item_group,
    work_item,
    unit,
    planned_volume,
    MIN(created_at),
    MAX(updated_at),
    NULL
FROM volumes
GROUP BY project_id, ahsp_id, item_group, work_item, unit, planned_volume;

UPDATE volumes v
SET boq_item_id = b.id
FROM boq_items b
WHERE b.project_id = v.project_id
  AND b.ahsp_id IS NOT DISTINCT FROM v.ahsp_id
  AND b.item_group = v.item_group
  AND b.work_item = v.work_item
  AND b.unit = v.unit
  AND b.planned_volume = v.planned_volume;

UPDATE rab_items r
SET boq_item_id = v.boq_item_id
FROM volumes v
WHERE v.id = r.volume_id;

ALTER TABLE volumes ALTER COLUMN boq_item_id SET NOT NULL;

ALTER TABLE volumes
    ADD CONSTRAINT volumes_boq_item_id_fkey
        FOREIGN KEY (boq_item_id) REFERENCES boq_items(id) ON DELETE CASCADE;

CREATE INDEX IF NOT EXISTS volumes_boq_item_id_idx ON volumes (boq_item_id);

ALTER TABLE rab_items
    ADD CONSTRAINT rab_items_boq_item_id_fkey
        FOREIGN KEY (boq_item_id) REFERENCES boq_items(id) ON DELETE SET NULL;

ALTER TABLE volumes DROP CONSTRAINT IF EXISTS volumes_project_id_fkey;
ALTER TABLE volumes DROP CONSTRAINT IF EXISTS volumes_ahsp_id_fkey;
DROP INDEX IF EXISTS volumes_project_id_idx;
DROP INDEX IF EXISTS volumes_ahsp_id_idx;
ALTER TABLE volumes DROP COLUMN IF EXISTS project_id;
ALTER TABLE volumes DROP COLUMN IF EXISTS item_group;
ALTER TABLE volumes DROP COLUMN IF EXISTS ahsp_id;
ALTER TABLE volumes DROP COLUMN IF EXISTS work_item;
ALTER TABLE volumes DROP COLUMN IF EXISTS unit;
ALTER TABLE volumes DROP COLUMN IF EXISTS planned_volume;

ALTER TABLE rab_items DROP CONSTRAINT IF EXISTS rab_items_volume_id_fkey;
DROP INDEX IF EXISTS rab_items_volume_id_idx;
ALTER TABLE rab_items DROP COLUMN IF EXISTS volume_id;
