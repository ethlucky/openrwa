-- Rollback file_uploads table
DROP TRIGGER IF EXISTS trigger_update_file_uploads_updated_at ON file_uploads;
DROP FUNCTION IF EXISTS update_file_uploads_updated_at();
DROP TABLE IF EXISTS file_uploads CASCADE;
