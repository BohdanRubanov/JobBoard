package ratelimit

import (
	"context"
	"sync"
	"time"
)

type memoryEntry struct {
	count     int
	expiresAt time.Time
}

// MemoryLimiter is an in-process fallback when Redis is unavailable.
type MemoryLimiter struct {
	mu      sync.Mutex
	entries map[string]memoryEntry
}

func NewMemoryLimiter() *MemoryLimiter {
	return &MemoryLimiter{entries: make(map[string]memoryEntry)}
}

func (m *MemoryLimiter) Allow(_ context.Context, key string, limit int, window time.Duration) (bool, time.Duration, error) {
	if limit <= 0 {
		return true, 0, nil
	}
	if window <= 0 {
		window = time.Minute
	}

	now := time.Now()

	m.mu.Lock()
	defer m.mu.Unlock()

	entry := m.entries[key]
	if entry.expiresAt.IsZero() || now.After(entry.expiresAt) {
		entry = memoryEntry{expiresAt: now.Add(window)}
	}
	entry.count++
	m.entries[key] = entry

	for storedKey, stored := range m.entries {
		if now.After(stored.expiresAt) {
			delete(m.entries, storedKey)
		}
	}

	retryAfter := time.Until(entry.expiresAt)
	if retryAfter < 0 {
		retryAfter = window
	}

	return entry.count <= limit, retryAfter, nil
}
