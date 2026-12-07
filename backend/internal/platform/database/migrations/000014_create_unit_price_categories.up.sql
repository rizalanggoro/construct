CREATE TABLE IF NOT EXISTS unit_price_categories (
    id          bigserial PRIMARY KEY,
    code        varchar(32) NOT NULL UNIQUE,
    name        varchar(255) NOT NULL DEFAULT '',
    code_prefix varchar(8) NOT NULL DEFAULT 'UP',
    sort_order  int NOT NULL DEFAULT 0,
    is_active   boolean NOT NULL DEFAULT true,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    deleted_at  timestamptz
);

-- Default categories are demo data and are only seeded in development by the
-- application seeder; a fresh database starts with no categories.

DO $$
DECLARE
    check_name text;
BEGIN
    SELECT conname INTO check_name
    FROM pg_constraint
    WHERE conrelid = 'unit_prices'::regclass
      AND contype = 'c'
      AND pg_get_constraintdef(oid) LIKE '%category%';

    IF check_name IS NOT NULL THEN
        EXECUTE format('ALTER TABLE unit_prices DROP CONSTRAINT %I', check_name);
    END IF;
END $$;

ALTER TABLE unit_prices ADD CONSTRAINT unit_prices_category_fkey
    FOREIGN KEY (category) REFERENCES unit_price_categories(code)
    ON UPDATE CASCADE ON DELETE RESTRICT;
