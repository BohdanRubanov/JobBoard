package cache

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestGetJSONCacheHitMiss(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	store := NewNoopCache()
	calls := 0

	result, err := GetJSON(ctx, store, "jobboard:test:key", time.Minute, func() (string, error) {
		calls++
		return "value", nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "value" || calls != 1 {
		t.Fatalf("expected single fetch, got result=%q calls=%d", result, calls)
	}

	result, err = GetJSON(ctx, store, "jobboard:test:key", time.Minute, func() (string, error) {
		calls++
		return "other", nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "other" || calls != 2 {
		t.Fatalf("noop cache should miss every time, got result=%q calls=%d", result, calls)
	}
}

func TestGetJSONReturnsFetchError(t *testing.T) {
	t.Parallel()

	_, err := GetJSON(context.Background(), NewNoopCache(), "key", time.Minute, func() (int, error) {
		return 0, errors.New("db down")
	})
	if err == nil {
		t.Fatal("expected fetch error")
	}
}
