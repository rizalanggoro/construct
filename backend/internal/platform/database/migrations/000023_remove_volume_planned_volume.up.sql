-- Target volume (volume rencana) is no longer stored on take-off rows.
ALTER TABLE volumes DROP COLUMN IF EXISTS planned_volume;
