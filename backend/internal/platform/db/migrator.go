package db

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Direction string

const (
	DirectionUp   Direction = "up"
	DirectionDown Direction = "down"
)

type Migrator struct {
	pool *pgxpool.Pool
	dir  string
}

type migrationFile struct {
	Version int64
	Name    string
	Path    string
}

var migrationPattern = regexp.MustCompile(`^(\d+)_.*\.(up|down)\.sql$`)

func NewMigrator(pool *pgxpool.Pool, dir string) *Migrator {
	return &Migrator{
		pool: pool,
		dir:  dir,
	}
}

func (m *Migrator) Up(ctx context.Context, steps int) error {
	if err := m.ensureSchemaMigrations(ctx); err != nil {
		return err
	}

	applied, err := m.appliedVersions(ctx)
	if err != nil {
		return err
	}

	files, err := migrationFiles(m.dir, DirectionUp)
	if err != nil {
		return err
	}

	appliedCount := 0
	for _, file := range files {
		if applied[file.Version] {
			continue
		}

		if err := m.applyFile(ctx, file, DirectionUp); err != nil {
			return err
		}

		appliedCount++
		if steps > 0 && appliedCount >= steps {
			break
		}
	}

	return nil
}

func (m *Migrator) Down(ctx context.Context, steps int) error {
	if err := m.ensureSchemaMigrations(ctx); err != nil {
		return err
	}

	files, err := migrationFiles(m.dir, DirectionDown)
	if err != nil {
		return err
	}

	fileMap := make(map[int64]migrationFile, len(files))
	for _, file := range files {
		fileMap[file.Version] = file
	}

	versions, err := m.appliedVersionsOrdered(ctx)
	if err != nil {
		return err
	}

	if len(versions) == 0 {
		return nil
	}

	if steps <= 0 {
		steps = 1
	}

	for idx, version := range versions {
		if idx >= steps {
			break
		}

		file, ok := fileMap[version]
		if !ok {
			return fmt.Errorf("missing down migration file for version %d", version)
		}

		if err := m.applyFile(ctx, file, DirectionDown); err != nil {
			return err
		}
	}

	return nil
}

func (m *Migrator) ensureSchemaMigrations(ctx context.Context) error {
	const query = `
CREATE TABLE IF NOT EXISTS schema_migrations (
	version BIGINT PRIMARY KEY,
	name TEXT NOT NULL,
	applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);`

	_, err := m.pool.Exec(ctx, query)
	if err != nil {
		return fmt.Errorf("ensure schema_migrations: %w", err)
	}

	return nil
}

func (m *Migrator) appliedVersions(ctx context.Context) (map[int64]bool, error) {
	rows, err := m.pool.Query(ctx, `SELECT version FROM schema_migrations`)
	if err != nil {
		return nil, fmt.Errorf("query applied versions: %w", err)
	}
	defer rows.Close()

	out := make(map[int64]bool)
	for rows.Next() {
		var version int64
		if err := rows.Scan(&version); err != nil {
			return nil, fmt.Errorf("scan applied version: %w", err)
		}

		out[version] = true
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate applied versions: %w", err)
	}

	return out, nil
}

func (m *Migrator) appliedVersionsOrdered(ctx context.Context) ([]int64, error) {
	rows, err := m.pool.Query(ctx, `SELECT version FROM schema_migrations ORDER BY version DESC`)
	if err != nil {
		return nil, fmt.Errorf("query ordered applied versions: %w", err)
	}
	defer rows.Close()

	var versions []int64
	for rows.Next() {
		var version int64
		if err := rows.Scan(&version); err != nil {
			return nil, fmt.Errorf("scan ordered applied version: %w", err)
		}

		versions = append(versions, version)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate ordered applied versions: %w", err)
	}

	return versions, nil
}

func (m *Migrator) applyFile(ctx context.Context, file migrationFile, direction Direction) error {
	sqlBytes, err := os.ReadFile(file.Path)
	if err != nil {
		return fmt.Errorf("read migration file %s: %w", file.Path, err)
	}

	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin migration tx: %w", err)
	}

	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()

	if _, err := tx.Exec(ctx, string(sqlBytes)); err != nil {
		return fmt.Errorf("execute migration %s: %w", file.Name, err)
	}

	switch direction {
	case DirectionUp:
		if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations (version, name) VALUES ($1, $2)`, file.Version, file.Name); err != nil {
			return fmt.Errorf("insert schema migration row: %w", err)
		}
	case DirectionDown:
		if _, err := tx.Exec(ctx, `DELETE FROM schema_migrations WHERE version = $1`, file.Version); err != nil {
			return fmt.Errorf("delete schema migration row: %w", err)
		}
	default:
		return fmt.Errorf("unsupported migration direction: %s", direction)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit migration %s: %w", file.Name, err)
	}

	committed = true
	return nil
}

func migrationFiles(dir string, direction Direction) ([]migrationFile, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("migrations directory does not exist: %s", dir)
		}

		return nil, fmt.Errorf("read migrations directory: %w", err)
	}

	files := make([]migrationFile, 0, len(entries))
	suffix := "." + string(direction) + ".sql"

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if !strings.HasSuffix(name, suffix) {
			continue
		}

		match := migrationPattern.FindStringSubmatch(name)
		if len(match) != 3 {
			return nil, fmt.Errorf("invalid migration filename: %s", name)
		}

		version, err := strconv.ParseInt(match[1], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("parse migration version %s: %w", name, err)
		}

		files = append(files, migrationFile{
			Version: version,
			Name:    name,
			Path:    filepath.Join(dir, name),
		})
	}

	sort.Slice(files, func(i, j int) bool {
		return files[i].Version < files[j].Version
	})

	return files, nil
}
