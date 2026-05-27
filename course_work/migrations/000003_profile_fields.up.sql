ALTER TABLE candidate_profiles
    ADD COLUMN headline TEXT NULL,
    ADD COLUMN bio TEXT NULL,
    ADD COLUMN phone TEXT NULL,
    ADD COLUMN city TEXT NULL,
    ADD COLUMN country TEXT NULL,
    ADD COLUMN current_title TEXT NULL,
    ADD COLUMN years_experience INTEGER NULL,
    ADD COLUMN expected_salary_min INTEGER NULL,
    ADD COLUMN expected_salary_max INTEGER NULL,
    ADD COLUMN salary_currency TEXT NULL,
    ADD COLUMN linkedin_url TEXT NULL,
    ADD COLUMN portfolio_url TEXT NULL;

ALTER TABLE candidate_profiles
    ADD CONSTRAINT candidate_profiles_years_experience_non_negative CHECK (years_experience IS NULL OR years_experience >= 0),
    ADD CONSTRAINT candidate_profiles_expected_salary_min_non_negative CHECK (expected_salary_min IS NULL OR expected_salary_min >= 0),
    ADD CONSTRAINT candidate_profiles_expected_salary_max_non_negative CHECK (expected_salary_max IS NULL OR expected_salary_max >= 0),
    ADD CONSTRAINT candidate_profiles_expected_salary_range_valid CHECK (
        expected_salary_min IS NULL
        OR expected_salary_max IS NULL
        OR expected_salary_min <= expected_salary_max
    );

ALTER TABLE recruiter_profiles
    ADD COLUMN job_title TEXT NULL,
    ADD COLUMN phone TEXT NULL;

ALTER TABLE companies
    ADD COLUMN description TEXT NULL,
    ADD COLUMN website_url TEXT NULL,
    ADD COLUMN industry TEXT NULL,
    ADD COLUMN size_range TEXT NULL,
    ADD COLUMN country TEXT NULL,
    ADD COLUMN city TEXT NULL;
