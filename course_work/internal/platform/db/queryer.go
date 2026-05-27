package db

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Querier interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type querierContextKey struct{}

func WithQuerier(ctx context.Context, querier Querier) context.Context {
	return context.WithValue(ctx, querierContextKey{}, querier)
}

func QuerierFromContext(ctx context.Context, fallback *pgxpool.Pool) Querier {
	if querier, ok := ctx.Value(querierContextKey{}).(Querier); ok {
		return querier
	}

	return fallback
}
