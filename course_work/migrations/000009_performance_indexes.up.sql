-- Partial index for salary insights query: filters published vacancies with both salary fields set.
-- Covers the WHERE clause: status = 'published' AND salary_min IS NOT NULL AND salary_max IS NOT NULL.
CREATE INDEX IF NOT EXISTS idx_vacancies_salary_insights
    ON vacancies (salary_min, salary_max, title, seniority_level, workplace_type)
    WHERE status = 'published' AND salary_min IS NOT NULL AND salary_max IS NOT NULL;

-- Partial index on companies for the public listing WHERE c.status = 'active'.
CREATE INDEX IF NOT EXISTS idx_companies_active_name
    ON companies (lower(name), created_at)
    WHERE status = 'active';

-- Improve ILIKE search on vacancy title for relevance sort (requires pg_trgm if available).
-- Falls back gracefully if extension is not installed.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'pg_trgm') THEN
        EXECUTE 'CREATE INDEX IF NOT EXISTS idx_vacancies_title_trgm ON vacancies USING gin (lower(title) gin_trgm_ops) WHERE status = ''published''';
    END IF;
END$$;
