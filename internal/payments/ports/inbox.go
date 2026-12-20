package ports

import (
	"context"
	"errors"
	"time"
)

var ErrInboxMessageNotPending = errors.New("inbox message is missing or already processed")

type InboxMessage struct {
	ID             string
	AggregateID    string
	IdempotencyKey string
	Topic          string
	DataType       string
	Payload        []byte
	CreatedAt      time.Time
	HandledAt      *time.Time
}

type InboxRepository interface {
	AddMessage(ctx context.Context, message InboxMessage) error
	GetPending(ctx context.Context) ([]InboxMessage, error)
	MarkProcessed(ctx context.Context, messageID string) error
}
