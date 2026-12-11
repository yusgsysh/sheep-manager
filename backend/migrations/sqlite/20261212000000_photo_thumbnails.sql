-- 20261212000000_photo_thumbnails.sql
-- Thumbnails are generated at upload time, and lazily for photos uploaded
-- before this migration. Existing rows stay valid; the service backfills the
-- columns the first time a thumbnail is requested.

ALTER TABLE sheep_photos ADD COLUMN thumbnail_key text;
ALTER TABLE sheep_photos ADD COLUMN thumbnail_mime_type text;
ALTER TABLE sheep_photos ADD COLUMN thumbnail_file_size integer;
ALTER TABLE sheep_photos ADD COLUMN thumbnail_width integer;
ALTER TABLE sheep_photos ADD COLUMN thumbnail_height integer;
