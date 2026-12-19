package ports

import (
	"context"
	"hw-4/internal/payments/entities"
)

type PaymentTransaction interface {
	DeductMoney(ctx context.Context, userID string, money entities.Money) error
	MarkProcessed(ctx context.Context, messageID string) error
	AddOutboxMessage(ctx context.Context, message OutboxMessage) error
}

type UnitOfWork interface {
	Run(ctx context.Context, fn func(PaymentTransaction) error) error
}
