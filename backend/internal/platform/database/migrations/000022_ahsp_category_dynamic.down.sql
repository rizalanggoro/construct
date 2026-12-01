ALTER TABLE ahsp_items DROP CONSTRAINT IF EXISTS ahsp_items_category_fkey;
ALTER TABLE ahsp_items
    ADD CONSTRAINT ahsp_items_category_check
        CHECK (category IN ('LABOR', 'MATERIALS', 'EQUIPMENT'));
