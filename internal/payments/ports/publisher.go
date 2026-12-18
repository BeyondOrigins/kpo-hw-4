package ports

import (
	"context"
	"hw-4/internal/id"
	"hw-4/internal/payments/entities"
	"time"
)

type PaymentEvent struct {
	EventID   id.ID
	OccuredAt time.Time
	Amount    entities.Money
}

type MessagePublisher interface {
	Publish(ctx context.Context, event OutboxEvent) error
}
