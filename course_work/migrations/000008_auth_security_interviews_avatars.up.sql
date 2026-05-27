ALTER TABLE users
    ADD COLUMN google_subject_id TEXT NULL UNIQUE,
    ADD COLUMN avatar_file_id UUID NULL REFERENCES files (id) ON DELETE SET NULL,
    ADD COLUMN avatar_url TEXT NULL;

CREATE INDEX idx_users_google_subject_id ON users (google_subject_id) WHERE google_subject_id IS NOT NULL;

ALTER TABLE files
    DROP CONSTRAINT files_purpose_check,
    ADD CONSTRAINT files_purpose_check CHECK (purpose IN ('resume', 'avatar'));

CREATE TABLE user_two_factor_settings (
    user_id UUID PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    totp_secret_encrypted TEXT NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    enabled_at TIMESTAMPTZ NULL
);

CREATE TRIGGER trg_user_two_factor_settings_set_updated_at
BEFORE UPDATE ON user_two_factor_settings
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

CREATE TABLE two_factor_login_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_two_factor_login_tokens_user_id ON two_factor_login_tokens (user_id);
CREATE INDEX idx_two_factor_login_tokens_expires_at ON two_factor_login_tokens (expires_at);

ALTER TABLE notifications
    DROP CONSTRAINT notifications_type_check,
    ADD CONSTRAINT notifications_type_check CHECK (
        type IN (
            'application_submitted',
            'application_stage_changed',
            'application_rejected',
            'application_hired',
            'vacancy_saved',
            'security_alert',
            'system',
            'interview_scheduled',
            'interview_rescheduled',
            'interview_cancelled'
        )
    );

CREATE TABLE interviews (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id UUID NOT NULL REFERENCES applications (id) ON DELETE CASCADE,
    vacancy_id UUID NOT NULL REFERENCES vacancies (id) ON DELETE CASCADE,
    candidate_user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    recruiter_user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    company_id UUID NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
    scheduled_at TIMESTAMPTZ NOT NULL,
    duration_minutes INT NOT NULL DEFAULT 30,
    location TEXT NULL,
    meeting_url TEXT NULL,
    notes TEXT NULL,
    status TEXT NOT NULL DEFAULT 'scheduled' CHECK (status IN ('scheduled', 'rescheduled', 'cancelled', 'completed')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    cancelled_at TIMESTAMPTZ NULL,
    CONSTRAINT interviews_duration_positive CHECK (duration_minutes > 0 AND duration_minutes <= 480)
);

CREATE TRIGGER trg_interviews_set_updated_at
BEFORE UPDATE ON interviews
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

CREATE INDEX idx_interviews_application_scheduled_at ON interviews (application_id, scheduled_at DESC);
CREATE INDEX idx_interviews_candidate_scheduled_at ON interviews (candidate_user_id, scheduled_at DESC);
CREATE INDEX idx_interviews_company_scheduled_at ON interviews (company_id, scheduled_at DESC);
