package adapters

import (
	"context"
	"hw-4/internal/payments/entities"
	"hw-4/internal/payments/ports"

	"github.com/jackc/pgx/v5"
)

type PostrgesPaymentTransaction struct {
	tx pgx.Tx
}

func (t *PostrgesPaymentTransaction) DeductMoney(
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

func (t *PostrgesPaymentTransaction) MarkProcessed(
	ctx context.Context,
	messageID string,
) error {
	return nil
}

func (t *PostrgesPaymentTransaction) AddOutboxMessage(
	ctx context.Context,
	message ports.OutboxMessage,
) error {
	return nil
}
