DROP INDEX IF EXISTS idx_users_google_subject_id;

ALTER TABLE users
    DROP CONSTRAINT IF EXISTS users_google_subject_id_key,
    DROP COLUMN IF EXISTS google_subject_id;
