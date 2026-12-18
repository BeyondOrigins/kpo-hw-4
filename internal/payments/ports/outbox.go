package ports

import (
	"context"
	"hw-4/internal/id"
)

type OutboxEvent struct {
	EventID id.ID
	Topic   string
	Payload []byte
}

type OutboxRepository interface {
	GetPending(ctx context.Context) ([]OutboxEvent, error)
	MarkPublished(ctx context.Context, id id.ID) error
	AddEvent(ctx context.Context, event OutboxEvent) error
}
