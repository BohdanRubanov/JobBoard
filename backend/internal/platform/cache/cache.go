package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"time"
)

type Cache interface {
	Get(ctx context.Context, key string) ([]byte, bool, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	Delete(ctx context.Context, keys ...string) error
	DeleteByPattern(ctx context.Context, pattern string) error
}

func HashParams(v any) string {
	data, _ := json.Marshal(v)
	h := fnv.New64a()
	h.Write(data)
	return fmt.Sprintf("%x", h.Sum64())
}

func GetJSON[T any](ctx context.Context, c Cache, key string, ttl time.Duration, fetch func() (T, error)) (T, error) {
	if raw, ok, err := c.Get(ctx, key); err == nil && ok {
		var result T
		if jsonErr := json.Unmarshal(raw, &result); jsonErr == nil {
			return result, nil
		}
	}

	result, err := fetch()
	if err != nil {
		return result, err
	}

	if raw, marshalErr := json.Marshal(result); marshalErr == nil {
		_ = c.Set(ctx, key, raw, ttl)
	}

	return result, nil
}
