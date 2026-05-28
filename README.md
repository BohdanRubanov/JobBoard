# JobBoard

<div align="center">
  <strong>Recruitment platform for candidates, recruiters, and administrators.</strong>
  <br />
  Jobs, applications, interviews, company profiles, notifications, admin tools, caching, rate limits, and secure auth.
  <br />
  <br />
  <img alt="Go" src="https://img.shields.io/badge/Go-1.24-00ADD8?style=flat-square&logo=go&logoColor=white" />
  <img alt="Fiber" src="https://img.shields.io/badge/Fiber-v2-00ADD8?style=flat-square&logo=go&logoColor=white" />
  <img alt="PostgreSQL" src="https://img.shields.io/badge/PostgreSQL-16-4169E1?style=flat-square&logo=postgresql&logoColor=white" />
  <img alt="Redis" src="https://img.shields.io/badge/Redis-7-DC382D?style=flat-square&logo=redis&logoColor=white" />
  <img alt="Next.js" src="https://img.shields.io/badge/Next.js-16-000000?style=flat-square&logo=nextdotjs&logoColor=white" />
  <img alt="React" src="https://img.shields.io/badge/React-19-61DAFB?style=flat-square&logo=react&logoColor=111111" />
  <img alt="TypeScript" src="https://img.shields.io/badge/TypeScript-5.7-3178C6?style=flat-square&logo=typescript&logoColor=white" />
  <img alt="Redux Toolkit" src="https://img.shields.io/badge/Redux_Toolkit-2.5-764ABC?style=flat-square&logo=redux&logoColor=white" />
  <img alt="Sass" src="https://img.shields.io/badge/SCSS_Modules-CC6699?style=flat-square&logo=sass&logoColor=white" />
  <img alt="Docker" src="https://img.shields.io/badge/Docker_Compose-2496ED?style=flat-square&logo=docker&logoColor=white" />
</div>

<br />

<p align="center">
  <img src="frontend/public/design/platform-hero.png" alt="Public job board preview" width="49%" />
  <img src="frontend/public/design/recruiter-dashboard.png" alt="Recruiter dashboard preview" width="49%" />
</p>

## Overview

JobBoard is a full-stack course project that covers the main recruitment workflows:

- public job and company discovery;
- candidate profile, resumes, saved jobs, applications, and interviews;
- recruiter company profile, vacancy management, applicant review, and CSV export;
- admin dashboard for users, companies, vacancies, applications, analytics, and audit logs;
- JWT sessions, email verification, two-factor authentication, Redis cache, rate limiting, and local file storage.

The interface is written in Ukrainian.

## Tech Stack

| Layer | Stack |
|---|---|
| Backend | Go, Fiber, pgx, PostgreSQL, Redis, zap |
| Frontend | Next.js App Router, React, TypeScript, Redux Toolkit, RTK Query |
| Styling | SCSS Modules |
| Auth | JWT access/refresh tokens, Argon2id, TOTP |
| Docs | OpenAPI YAML served by the API |
| Local infra | Docker Compose |

## Repository

```text
course_web/
├── course_work/      Go REST API
├── frontend/         Next.js client
└── README.md
```

Backend details are in [course_work/README.md](course_work/README.md).
Frontend details are in [frontend/README.md](frontend/README.md).

## Local Setup

Backend:

```sh
cd course_work
cp .env.example .env
docker compose up -d postgres redis
go run ./cmd/migrate -direction up
go run ./cmd/seed
go run ./cmd/api
```

Frontend:

```sh
cd frontend
cp .env.example .env.local
npm install
npm run dev
```

URLs:

| Service | URL |
|---|---|
| Frontend | `http://localhost:3000` |
| API | `http://localhost:8080` |
| OpenAPI | `http://localhost:8080/docs/openapi.yaml` |

## Docker

```sh
cd course_work
make up
make seed-dev
```

```sh
make down
```

## Demo Accounts

The seed command creates demo users with deterministic UUIDs.

| Role | Email |
|---|---|
| Admin | `admin@jobboard.local` |
| Recruiter | `recruiter.globaltech@example.com` |
| Recruiter | `recruiter.datacraft@example.com` |
| Recruiter | `recruiter.designhub@example.com` |
| Recruiter | `recruiter.finapp@example.com` |
| Candidate | `candidate.bohdan@example.com` |
| Candidate | `candidate.anna@example.com` |

Password for every seeded account: `Password123!`

For admin access, keep `admin@jobboard.local` in `ADMIN_EMAILS`.

## Checks

Backend:

```sh
cd course_work
go build ./...
go vet ./...
go test ./... -count=1
```

Frontend:

```sh
cd frontend
npm run type-check
npm run lint
npm run build
```
