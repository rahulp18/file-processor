ALTER TABLE files
ADD COLUMN IF NOT EXISTS file_path TEXT;

UPDATE files
SET file_path = 'uploads/' || stored_name
WHERE file_path IS NULL;
