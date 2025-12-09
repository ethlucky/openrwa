-- Add admin_notes column to assets table for storing approval/rejection reasons
ALTER TABLE assets ADD COLUMN IF NOT EXISTS admin_notes TEXT DEFAULT '';
