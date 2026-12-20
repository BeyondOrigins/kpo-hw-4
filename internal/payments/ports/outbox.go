package ports

import (
	"context"
	"time"
)

type OutboxMessage struct {
	ID             string
	AggregateID    string
	IdempotencyKey string
	Topic          string
	DataType       string
	Payload        []byte
	CreatedAt      time.Time
	PublishedAt    *time.Time
}

type OutboxRepository interface {
	GetPending(ctx context.Context) ([]OutboxMessage, error)
	MarkPublished(ctx context.Context, id string) error
	AddMessage(ctx context.Context, event OutboxMessage) error
	DeleteMessage(id string) error
}
