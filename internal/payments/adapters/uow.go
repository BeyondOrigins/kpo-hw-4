package adapters

import (
	"context"
	"hw-4/internal/payments/entities"
	"hw-4/internal/payments/ports"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresPaymentTransaction struct {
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
	fn func(ports.PaymentTransaction) error,
) error {
	return pgx.BeginFunc(ctx, uow.pool, func(tx pgx.Tx) error {
		return fn(&PostgresPaymentTransaction{tx: tx})
	})
}

func (t *PostgresPaymentTransaction) DeductMoney(
	ctx context.Context,
	userID string,
	money entities.Money,
) error {
	acc, err := getAccountForUpdate(ctx, t.tx, userID)
	if err != nil {
		return err
	}
	if err = acc.DeductMoney(money); err != nil {
		return err
	}
	if _, err := t.tx.Exec(
		ctx,
		"UPDATE accounts SET balance = $1 WHERE user_id = $2",
		acc.GetBalance(),
		acc.GetUserID(),
	); err != nil {
		return err
	}
	return nil
}

func (t *PostgresPaymentTransaction) MarkProcessed(
	ctx context.Context,
	messageID string,
) error {
	return markInboxProcessed(ctx, t.tx, messageID)
}

func (t *PostgresPaymentTransaction) AddOutboxMessage(
	ctx context.Context,
	message ports.OutboxMessage,
) error {
	return addOutboxMessage(ctx, t.tx, message)
}
