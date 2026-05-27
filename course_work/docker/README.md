Docker Compose is defined in `../docker-compose.yml`.

Useful commands from `course_work`:

```sh
docker compose up -d postgres
go run ./cmd/migrate -direction up
docker compose exec -T postgres psql -U job_platform -d job_platform < seeds/dev.sql
docker compose up -d api
```

The API container uses `postgres` as the database host. Local `go run ./cmd/api` uses `localhost` through `.env.example`.
