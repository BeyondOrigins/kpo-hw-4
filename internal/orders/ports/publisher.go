package ports

import (
	"context"
	"hw-4/internal/orders/entities"
)

type PaymentCommand struct {
	MessageID      string
	IdempotencyKey string
	OrderID        string
	UserID         string
	Amount         entities.Money
}

type MessagePublisher interface {
	Publish(ctx context.Context, command PaymentCommand) error
}
