package idempotency

import (
	"context"
	"errors"
	"sync"
	"time"
)

var ErrConflict = errors.New("idempotency key already used with different input")

type Entry struct {
	Key       string
	Digest    string
	Response  []byte
	ExpiresAt time.Time
}

type Store interface {
	Reserve(context.Context, string, string, time.Time) (Entry, bool, error)
	Commit(context.Context, Entry) error
	Abort(context.Context, Entry) error
}

type Memory struct {
	mu      sync.Mutex
	entries map[string]Entry
	waiters map[string]chan struct{}
	now     func() time.Time
}

func NewMemory() *Memory { return NewMemoryWithClock(func() time.Time { return time.Now().UTC() }) }

func NewMemoryWithClock(now func() time.Time) *Memory {
	return &Memory{entries: make(map[string]Entry), waiters: make(map[string]chan struct{}), now: now}
}

func (m *Memory) Reserve(ctx context.Context, key, digest string, expires time.Time) (Entry, bool, error) {
	if err := ctx.Err(); err != nil {
		return Entry{}, false, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	previous, exists := m.entries[key]
	if exists && previous.ExpiresAt.After(m.now().UTC()) {
		if previous.Digest != digest || len(previous.Response) != 0 {
			return Entry{}, false, ErrConflict
		}
		return previous, false, nil
	}
	entry := Entry{Key: key, Digest: digest, ExpiresAt: expires.UTC()}
	m.entries[key] = entry
	return entry, false, nil
}

func (m *Memory) Commit(ctx context.Context, entry Entry) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	previous, ok := m.entries[entry.Key]
	if !ok || previous.Digest != entry.Digest {
		return ErrConflict
	}
	entry.Response = append([]byte(nil), entry.Response...)
	m.entries[entry.Key] = entry
	return nil
}

func (m *Memory) Abort(ctx context.Context, entry Entry) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	current, ok := m.entries[entry.Key]
	if !ok || current.Digest != entry.Digest || len(current.Response) > 0 {
		return nil
	}
	delete(m.entries, entry.Key)
	return nil
}
