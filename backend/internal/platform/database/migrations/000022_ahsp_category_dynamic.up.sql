-- AHSP item categories follow the dynamic unit price category master.
DO $$
DECLARE
    check_name text;
BEGIN
    SELECT conname INTO check_name
    FROM pg_constraint
    WHERE conrelid = 'ahsp_items'::regclass
      AND contype = 'c'
      AND pg_get_constraintdef(oid) LIKE '%category%';

    IF check_name IS NOT NULL THEN
        EXECUTE format('ALTER TABLE ahsp_items DROP CONSTRAINT %I', check_name);
    END IF;
END $$;

ALTER TABLE ahsp_items DROP CONSTRAINT IF EXISTS ahsp_items_category_fkey;
ALTER TABLE ahsp_items
    ADD CONSTRAINT ahsp_items_category_fkey
        FOREIGN KEY (category) REFERENCES unit_price_categories(code)
        ON UPDATE CASCADE ON DELETE RESTRICT;
