package ports

import (
	"context"
	"hw-4/internal/orders/entities"
	"time"
)

type PaymentMessage struct {
	MessageID      string
	UserID         string
	OrderID        string
	Status         entities.OrderStatus
	IdempotencyKey string
	OccuredAt      time.Time
	Amount         entities.Money
}

type HandlerFunc func(context.Context, PaymentMessage) error

type MessageConsumer interface {
	Consume(
		ctx context.Context,
		topic string,
		handler HandlerFunc,
	) error
}
