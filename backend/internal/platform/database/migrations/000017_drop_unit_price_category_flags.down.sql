ALTER TABLE unit_price_categories ADD COLUMN sort_order int NOT NULL DEFAULT 0;
ALTER TABLE unit_price_categories ADD COLUMN is_active boolean NOT NULL DEFAULT true;
