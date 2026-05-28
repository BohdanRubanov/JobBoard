package cache

import (
	"context"
	"time"
)

type NoopCache struct{}

func NewNoopCache() *NoopCache { return &NoopCache{} }

func (n *NoopCache) Get(_ context.Context, _ string) ([]byte, bool, error)            { return nil, false, nil }
func (n *NoopCache) Set(_ context.Context, _ string, _ []byte, _ time.Duration) error { return nil }
func (n *NoopCache) Delete(_ context.Context, _ ...string) error                      { return nil }
func (n *NoopCache) DeleteByPattern(_ context.Context, _ string) error                { return nil }
