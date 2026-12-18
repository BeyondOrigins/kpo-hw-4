package ports

import (
	"context"
	"hw-4/internal/payments/entities"
)

type PaymentCommand struct {
	MessageID      string
	IdempotencyKey string
	OrderID        string
	UserID         string
	Amount         entities.Money
}

type HandlerFunc func(context.Context, PaymentCommand) error

type MessageConsumer interface {
	Consume(
		ctx context.Context,
		topic string,
		handler HandlerFunc,
	) error
}
