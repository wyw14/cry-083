package outbox

import (
	"context"
	"errors"
	"sync"
	"time"
)

type Status string

const (
	Pending    Status = "pending"
	Processing Status = "processing"
	Sent       Status = "sent"
	Dead       Status = "dead"
)

type Message struct {
	ID          string
	Topic       string
	AggregateID string
	Payload     []byte
	Attempts    int
	NextAttempt time.Time
	Status      Status
	LastError   string
	CreatedAt   time.Time
}

type Queue interface {
	Enqueue(context.Context, Message) error
	Claim(context.Context, time.Time, int) ([]Message, error)
	MarkSent(context.Context, string) error
	Retry(context.Context, string, string, time.Time, int) error
}

type Memory struct {
	mu       sync.Mutex
	messages map[string]Message
}

func NewMemory() *Memory { return &Memory{messages: make(map[string]Message)} }

func (m *Memory) Enqueue(ctx context.Context, message Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if message.ID == "" || message.Topic == "" {
		return errors.New("message id and topic are required")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.messages[message.ID]; exists {
		return nil
	}
	message.Status = Pending
	message.Payload = append([]byte(nil), message.Payload...)
	m.messages[message.ID] = message
	return nil
}

func (m *Memory) Claim(ctx context.Context, now time.Time, limit int) ([]Message, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	result := make([]Message, 0, limit)
	for id, item := range m.messages {
		if item.Status == Pending && !item.NextAttempt.After(now) {
			item.Status = Processing
			m.messages[id] = item
			item.Payload = append([]byte(nil), item.Payload...)
			result = append(result, item)
			if len(result) == limit {
				break
			}
		}
	}
	return result, nil
}

func (m *Memory) MarkSent(ctx context.Context, id string) error {
	return m.update(ctx, id, func(item Message) Message {
		item.Status = Sent
		item.LastError = ""
		return item
	})
}

func (m *Memory) Retry(ctx context.Context, id, reason string, next time.Time, maxAttempts int) error {
	return m.update(ctx, id, func(item Message) Message {
		item.Attempts++
		item.LastError = reason
		item.NextAttempt = next.UTC()
		if item.Attempts >= maxAttempts {
			item.Status = Dead
		}
		return item
	})
}

func (m *Memory) update(ctx context.Context, id string, update func(Message) Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	item, ok := m.messages[id]
	if !ok {
		return errors.New("outbox message not found")
	}
	m.messages[id] = update(item)
	return nil
}
