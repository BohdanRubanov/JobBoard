DROP INDEX IF EXISTS idx_interviews_company_scheduled_at;
DROP INDEX IF EXISTS idx_interviews_candidate_scheduled_at;
DROP INDEX IF EXISTS idx_interviews_application_scheduled_at;
DROP TRIGGER IF EXISTS trg_interviews_set_updated_at ON interviews;
DROP TABLE IF EXISTS interviews;

ALTER TABLE notifications
    DROP CONSTRAINT IF EXISTS notifications_type_check,
    ADD CONSTRAINT notifications_type_check CHECK (
        type IN (
            'application_submitted',
            'application_stage_changed',
            'application_rejected',
            'application_hired',
            'vacancy_saved',
            'security_alert',
            'system'
        )
    );

DROP INDEX IF EXISTS idx_two_factor_login_tokens_expires_at;
DROP INDEX IF EXISTS idx_two_factor_login_tokens_user_id;
DROP TABLE IF EXISTS two_factor_login_tokens;

DROP TRIGGER IF EXISTS trg_user_two_factor_settings_set_updated_at ON user_two_factor_settings;
DROP TABLE IF EXISTS user_two_factor_settings;

ALTER TABLE files
    DROP CONSTRAINT IF EXISTS files_purpose_check,
    ADD CONSTRAINT files_purpose_check CHECK (purpose IN ('resume'));

DROP INDEX IF EXISTS idx_users_google_subject_id;
ALTER TABLE users
    DROP COLUMN IF EXISTS avatar_url,
    DROP COLUMN IF EXISTS avatar_file_id,
    DROP COLUMN IF EXISTS google_subject_id;
