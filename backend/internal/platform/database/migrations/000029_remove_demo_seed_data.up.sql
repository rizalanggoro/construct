-- 000029_remove_demo_seed_data: remove the demo workspace and lookup rows that
-- older migrations created. Fresh databases no longer seed them; this migration
-- cleans databases that already ran the previous migration contents (for
-- example production environments deployed before the change).
--
-- The delete is guarded: workspace 1 is only removed when it still carries the
-- demo name and contains no user-created data. Databases that already use it
-- (development seed data, or a production tenant) are left untouched.

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM workspaces
        WHERE id = 1 AND name IN ('PT Construct', 'PT Musashi')
    ) THEN
        RETURN;
    END IF;

    IF EXISTS (SELECT 1 FROM users              WHERE workspace_id = 1)
       OR EXISTS (SELECT 1 FROM projects        WHERE workspace_id = 1)
       OR EXISTS (SELECT 1 FROM schedules       WHERE workspace_id = 1)
       OR EXISTS (SELECT 1 FROM unit_prices     WHERE workspace_id = 1)
       OR EXISTS (SELECT 1 FROM ahsps           WHERE workspace_id = 1)
       OR EXISTS (SELECT 1 FROM volumes         WHERE workspace_id = 1)
       OR EXISTS (SELECT 1 FROM rab_items       WHERE workspace_id = 1)
       OR EXISTS (
            SELECT 1 FROM groups
            WHERE workspace_id = 1 AND code NOT IN ('A', 'B')
       )
       OR EXISTS (
            SELECT 1 FROM project_sections
            WHERE workspace_id = 1 AND code NOT IN ('GA Building', 'EHS', 'Wellfare')
       )
       OR EXISTS (
            SELECT 1 FROM project_plants
            WHERE workspace_id = 1 AND code NOT IN ('Cikarang', 'Karawang')
       )
       OR EXISTS (
            SELECT 1 FROM unit_price_categories
            WHERE workspace_id = 1 AND code NOT IN ('LABOR', 'MATERIALS', 'EQUIPMENT', 'OTHER')
       )
    THEN
        RETURN;
    END IF;

    DELETE FROM workspaces WHERE id = 1;
END $$;

SELECT setval(
    pg_get_serial_sequence('workspaces', 'id'),
    COALESCE((SELECT MAX(id) FROM workspaces), 1),
    (SELECT COUNT(*) > 0 FROM workspaces)
);
