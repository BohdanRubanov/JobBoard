package cache

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
)

func TestRedisCacheGetSetAndTTL(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("start miniredis: %v", err)
	}
	defer mr.Close()

	rc, err := NewRedisCache(mr.Addr(), "", 0)
	if err != nil {
		t.Fatalf("new redis cache: %v", err)
	}
	defer rc.Close()

	ctx := context.Background()
	key := "jobboard:v1:home:stats"
	value := []byte(`{"vacancies":1}`)

	if err := rc.Set(ctx, key, value, time.Minute); err != nil {
		t.Fatalf("set: %v", err)
	}

	got, ok, err := rc.Get(ctx, key)
	if err != nil || !ok {
		t.Fatalf("get: ok=%v err=%v", ok, err)
	}
	if string(got) != string(value) {
		t.Fatalf("unexpected value: %s", got)
	}

	if mr.TTL(key) <= 0 {
		t.Fatalf("expected TTL on cache key")
	}
}

func TestGetJSONRedisCacheHit(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("start miniredis: %v", err)
	}
	defer mr.Close()

	rc, err := NewRedisCache(mr.Addr(), "", 0)
	if err != nil {
		t.Fatalf("new redis cache: %v", err)
	}
	defer rc.Close()

	ctx := context.Background()
	calls := 0

	first, err := GetJSON(ctx, rc, "jobboard:test:hit", time.Minute, func() (int, error) {
		calls++
		return 42, nil
	})
	if err != nil || first != 42 || calls != 1 {
		t.Fatalf("first call: value=%d calls=%d err=%v", first, calls, err)
	}

	second, err := GetJSON(ctx, rc, "jobboard:test:hit", time.Minute, func() (int, error) {
		calls++
		return 0, nil
	})
	if err != nil || second != 42 || calls != 1 {
		t.Fatalf("cache hit expected: value=%d calls=%d err=%v", second, calls, err)
	}
}
