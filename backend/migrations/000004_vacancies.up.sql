CREATE TABLE vacancies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
    created_by_user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    slug TEXT NOT NULL UNIQUE,
    department TEXT NULL,
    employment_type TEXT NULL CHECK (employment_type IN ('full_time', 'part_time', 'contract', 'internship')),
    workplace_type TEXT NULL CHECK (workplace_type IN ('remote', 'hybrid', 'on_site')),
    seniority_level TEXT NULL CHECK (seniority_level IN ('junior', 'mid', 'senior', 'lead', 'staff')),
    city TEXT NULL,
    country TEXT NULL,
    salary_min INTEGER NULL,
    salary_max INTEGER NULL,
    salary_currency TEXT NULL,
    description TEXT NULL,
    requirements TEXT NULL,
    benefits TEXT NULL,
    status TEXT NOT NULL CHECK (status IN ('draft', 'published', 'closed', 'archived')),
    published_at TIMESTAMPTZ NULL,
    closed_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT vacancies_salary_min_non_negative CHECK (salary_min IS NULL OR salary_min >= 0),
    CONSTRAINT vacancies_salary_max_non_negative CHECK (salary_max IS NULL OR salary_max >= 0),
    CONSTRAINT vacancies_salary_range_valid CHECK (
        salary_min IS NULL
        OR salary_max IS NULL
        OR salary_min <= salary_max
    ),
    CONSTRAINT vacancies_salary_currency_length CHECK (
        salary_currency IS NULL
        OR char_length(salary_currency) = 3
    )
);

CREATE TRIGGER trg_vacancies_set_updated_at
BEFORE UPDATE ON vacancies
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

CREATE INDEX idx_vacancies_company_id_status ON vacancies (company_id, status);
CREATE INDEX idx_vacancies_created_by_user_id ON vacancies (created_by_user_id);
CREATE INDEX idx_vacancies_public_published_at ON vacancies (published_at DESC) WHERE status = 'published';
CREATE INDEX idx_vacancies_public_filters ON vacancies (workplace_type, employment_type, seniority_level);
CREATE INDEX idx_vacancies_location ON vacancies (city, country);
CREATE INDEX idx_vacancies_updated_at ON vacancies (updated_at DESC);

