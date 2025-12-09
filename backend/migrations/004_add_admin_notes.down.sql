-- Remove admin_notes column from assets table
ALTER TABLE assets DROP COLUMN IF EXISTS admin_notes;
