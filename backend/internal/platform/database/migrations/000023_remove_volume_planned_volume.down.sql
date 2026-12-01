-- Restore the column with a neutral default; previous values are not recoverable.
ALTER TABLE volumes ADD COLUMN IF NOT EXISTS planned_volume NUMERIC(14,4) NOT NULL DEFAULT 0;
