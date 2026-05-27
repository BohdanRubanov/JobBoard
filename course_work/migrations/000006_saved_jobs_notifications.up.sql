CREATE TABLE saved_jobs (
    candidate_user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    vacancy_id UUID NOT NULL REFERENCES vacancies (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (candidate_user_id, vacancy_id)
);

CREATE INDEX idx_saved_jobs_candidate_created_at ON saved_jobs (candidate_user_id, created_at DESC);
CREATE INDEX idx_saved_jobs_vacancy_id ON saved_jobs (vacancy_id);

CREATE TABLE notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    type TEXT NOT NULL CHECK (
        type IN (
            'application_submitted',
            'application_stage_changed',
            'application_rejected',
            'application_hired',
            'vacancy_saved',
            'security_alert',
            'system'
        )
    ),
    title TEXT NOT NULL,
    body TEXT NOT NULL,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    is_read BOOLEAN NOT NULL DEFAULT FALSE,
    read_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_notifications_user_read_created_at ON notifications (user_id, is_read, created_at DESC);
CREATE INDEX idx_notifications_user_created_at ON notifications (user_id, created_at DESC);
