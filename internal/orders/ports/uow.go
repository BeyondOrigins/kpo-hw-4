package ports

import (
	"context"
	"hw-4/internal/orders/entities"
)

type OrderTransaction interface {
	AddOrder(ctx context.Context, order entities.Order) error
	AddOutboxMessage(ctx context.Context, message OutboxMessage) error
}

type UnitOfWork interface {
	Run(ctx context.Context, fn func(OrderTransaction) error) error
}
