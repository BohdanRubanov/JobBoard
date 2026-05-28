# Job Platform API

## Local demo setup

1. Copy environment defaults:

```sh
cp .env.example .env
```

2. Start Postgres:

```sh
docker compose up -d postgres
```

If another local database already owns port 5432, use `POSTGRES_PORT=5433 docker compose up -d postgres` and set `DATABASE_URL=postgres://job_platform:job_platform@localhost:5433/job_platform?sslmode=disable`.

3. Run migrations and seed demo data:

```sh
go run ./cmd/migrate -direction up
docker compose exec -T postgres psql -U job_platform -d job_platform < seeds/dev.sql
```

4. Start the API:

```sh
go run ./cmd/api
```

5. Start the frontend from `../frontend`:

```sh
npm run dev -- --webpack
```

The API listens on `http://localhost:8080`; the frontend expects `NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1`.

Optional local feature configuration:

- `FRONTEND_URL`: public frontend origin used in email links, default `http://localhost:3000`.
- `EMAIL_ADAPTER`: use `log` for local stub logging or `smtp` to send real emails.
- `EMAIL_FROM`, `EMAIL_SMTP_HOST`, `EMAIL_SMTP_PORT`, `EMAIL_SMTP_USER`, `EMAIL_SMTP_PASSWORD`: SMTP settings used when `EMAIL_ADAPTER=smtp`.
- `TWO_FACTOR_ISSUER`: issuer label used in TOTP authenticator apps.
- `TWO_FACTOR_TEMP_TOKEN_TTL`: short lifetime for password-login 2FA challenge tokens, default `5m`.

## Docker demo path

```sh
docker compose up -d postgres api
docker compose exec -T postgres psql -U job_platform -d job_platform < seeds/dev.sql
```

The compose API service uses `postgres` as the database host and stores uploaded files in `./storage/uploads`, so local avatar, resume, and company logo folders are visible in the project tree.

## Demo data

The seed file creates a recruiter, candidate profile, company, public vacancies, saved jobs, an application, notifications, skills, experience, and education.

Seeded user rows are for relational demo data. For password-backed auth testing, register users through `/api/v1/auth/register` or the frontend sign-up screen so password hashes are created by the application.

## Checks

```sh
go build ./...
go vet ./...
go test ./... -count=1
```

Database-backed integration tests require an explicit test database:

```sh
TEST_DATABASE_URL=postgres://job_platform:job_platform@localhost:5432/job_platform?sslmode=disable make test-integration
```

When `TEST_DATABASE_URL` is missing, integration fixtures skip with a clear message instead of using a production or developer database by accident.

## File upload

Resume upload accepts PDF, DOCX, and TXT files up to 5MB. Avatar and company logo upload accept JPG, PNG, and WebP files up to 2MB and link the uploaded file to the current profile or company. Keep `HTTP_BODY_LIMIT_BYTES` at `6291456` or higher for local demos.

## Feature endpoints

- Two-factor authentication: `/api/v1/security/2fa/status`, `/setup`, `/enable`, `/disable`, plus `POST /api/v1/auth/2fa/verify` for login challenges.
- Interviews: recruiters can create, update, and cancel interviews for owned applications; candidates can view their own scheduled interviews.
- CSV export: `GET /api/v1/vacancies/:id/applicants/export.csv` downloads applicants for recruiter-owned vacancies.
- Public discovery: `GET /api/v1/companies`, `GET /api/v1/companies/:id`, and `GET /api/v1/salaries`.
