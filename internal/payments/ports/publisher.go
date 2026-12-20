package ports

import (
	"context"
	"hw-4/internal/payments/entities"
	"time"
)

type PaymentMessage struct {
	MessageID      string
	UserID         string
	OrderID        string
	Status         string
	IdempotencyKey string
	OccuredAt      time.Time
	Amount         entities.Money
}

type MessagePublisher interface {
	Publish(ctx context.Context, event PaymentMessage) error
}
