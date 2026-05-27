package testutil

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"course_work/internal/config"
	"course_work/internal/module"
	"course_work/internal/platform/db"
	"course_work/internal/transport/http/dto"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AppFixture struct {
	App *module.Application
}

type Envelope[T any] struct {
	Data  T               `json:"data"`
	Meta  json.RawMessage `json:"meta"`
	Error *dto.ErrorBody  `json:"error"`
}

func NewAppFixture(t *testing.T) *AppFixture {
	t.Helper()

	testDBURL := strings.TrimSpace(os.Getenv("TEST_DATABASE_URL"))
	if testDBURL == "" {
		t.Skip("skipping DB integration tests: TEST_DATABASE_URL is not set; run `make test-integration` with a reachable Postgres test database")
	}
	t.Setenv("DATABASE_URL", testDBURL)

	cfg, err := config.Load()
	if err != nil {
		if strings.Contains(err.Error(), "DATABASE_URL is required") {
			t.Skip("integration tests require DATABASE_URL or TEST_DATABASE_URL")
		}
		t.Fatalf("load config: %v", err)
	}

	cfg.DB.URL = testDBURL

	cfg.App.Env = "test"
	cfg.App.LogLevel = "error"
	cfg.RateLimit.Enabled = false

	ctx := context.Background()
	app, err := module.NewApplication(ctx, cfg)
	if err != nil {
		if isConnectionError(err) {
			t.Skipf("integration tests require reachable postgres: %v", err)
		}
		t.Fatalf("new application: %v", err)
	}

	t.Cleanup(func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = app.Shutdown(shutdownCtx)
	})

	migrator := db.NewMigrator(app.DB, cfg.DB.MigrationsDir)
	if err := migrator.Up(ctx, 0); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	ResetDatabase(t, app.DB)

	return &AppFixture{App: app}
}

func ResetDatabase(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	const query = `
TRUNCATE TABLE
	notifications,
	saved_jobs,
	applications,
	candidate_education,
	candidate_experiences,
	candidate_skills,
	files,
	vacancies,
	recruiter_profiles,
	candidate_profiles,
	companies,
	email_verification_tokens,
	password_reset_tokens,
	sessions,
	users
RESTART IDENTITY CASCADE;
`

	if _, err := pool.Exec(ctx, query); err != nil {
		t.Fatalf("truncate tables: %v", err)
	}
}

func DoJSONRequest[T any](t *testing.T, app *module.Application, method string, path string, token string, payload any) (int, T) {
	t.Helper()

	var body io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal payload: %v", err)
		}
		body = bytes.NewReader(raw)
	}

	req, err := http.NewRequest(method, path, body)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := app.HTTP.Test(req, int(5*time.Second.Milliseconds()))
	if err != nil {
		t.Fatalf("execute request: %v", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response body: %v", err)
	}

	var out T
	if len(data) > 0 {
		if err := json.Unmarshal(data, &out); err != nil {
			t.Fatalf("unmarshal response: %v; raw=%s", err, string(data))
		}
	}

	return resp.StatusCode, out
}

func RegisterCandidate(t *testing.T, app *module.Application, email string, password string) dto.AuthResponse {
	t.Helper()
	status, response := DoJSONRequest[Envelope[dto.AuthResponse]](t, app, http.MethodPost, "/api/v1/auth/register", "", map[string]any{
		"email":      email,
		"password":   password,
		"role":       "candidate",
		"first_name": "Cand",
		"last_name":  "User",
	})
	if status != http.StatusCreated {
		t.Fatalf("unexpected register candidate status: %d, error=%+v", status, response.Error)
	}

	return response.Data
}

func RegisterRecruiter(t *testing.T, app *module.Application, email string, password string, companyName string) dto.AuthResponse {
	t.Helper()
	status, response := DoJSONRequest[Envelope[dto.AuthResponse]](t, app, http.MethodPost, "/api/v1/auth/register", "", map[string]any{
		"email":        email,
		"password":     password,
		"role":         "recruiter",
		"first_name":   "Rec",
		"last_name":    "User",
		"company_name": companyName,
	})
	if status != http.StatusCreated {
		t.Fatalf("unexpected register recruiter status: %d, error=%+v", status, response.Error)
	}

	return response.Data
}

func Login(t *testing.T, app *module.Application, email string, password string) (int, Envelope[dto.AuthResponse]) {
	t.Helper()
	return DoJSONRequest[Envelope[dto.AuthResponse]](t, app, http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"email":    email,
		"password": password,
	})
}

func isConnectionError(err error) bool {
	var netErr net.Error
	return errors.As(err, &netErr) || strings.Contains(err.Error(), "connect: connection refused")
}
