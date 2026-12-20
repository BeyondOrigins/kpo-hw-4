package adapters

import (
	"context"
	"hw-4/internal/orders/entities"
	"hw-4/internal/orders/ports"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresOrderTransaction struct {
	tx pgx.Tx
}

type PostgresUnitOfWork struct {
	pool *pgxpool.Pool
}

func NewPostgresUnitOfWork(pool *pgxpool.Pool) *PostgresUnitOfWork {
	return &PostgresUnitOfWork{
		pool: pool,
	}
}

func (uow *PostgresUnitOfWork) Run(
	ctx context.Context,
	fn func(ports.OrderTransaction) error,
) error {
	return pgx.BeginFunc(ctx, uow.pool, func(tx pgx.Tx) error {
		return fn(&PostgresOrderTransaction{tx: tx})
	})
}

func (t *PostgresOrderTransaction) AddOrder(ctx context.Context, order entities.Order) error {
	_, err := t.tx.Exec(ctx, `
		INSERT INTO orders (id, user_id, amount, description, status)
		VALUES ($1, $2, $3, $4, $5)`,
		order.GetID(),
		order.GetUserID(),
		order.GetAmount(),
		order.GetDescription(),
		order.GetStatus(),
	)
	return err
}

func (t *PostgresOrderTransaction) AddOutboxMessage(
	ctx context.Context,
	message ports.OutboxMessage,
) error {
	_, err := t.tx.Exec(ctx, `
		INSERT INTO outbox (
			id, aggregate_id, idempotency_key, topic, data_type,
			payload, created_at, published_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		message.ID,
		message.AggregateID,
		message.IdempotencyKey,
		message.Topic,
		message.DataType,
		message.Payload,
		message.CreatedAt,
		message.PublishedAt,
	)
	return err
}
