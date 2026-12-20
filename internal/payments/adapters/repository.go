package adapters

import (
	"context"
	"errors"
	"hw-4/internal/payments/entities"
	"hw-4/internal/payments/ports"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresPaymentRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresPaymentRepository(pool *pgxpool.Pool) *PostgresPaymentRepository {
	return &PostgresPaymentRepository{
		pool: pool,
	}
}

func (repo *PostgresPaymentRepository) AddAccount(
	ctx context.Context,
	acc entities.Account,
) error {
	result, err := repo.pool.Exec(
		ctx,
		"INSERT INTO accounts (user_id, balance) VALUES ($1, $2) ON CONFLICT (user_id) DO NOTHING",
		acc.GetUserID(),
		acc.GetBalance(),
	)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ports.ErrAccountAlreadyExists
	}
	return nil
}

func (repo *PostgresPaymentRepository) TopUpAccount(
	ctx context.Context,
	userID string,
	money entities.Money,
) error {
	tx, err := repo.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	acc, err := getAccountForUpdate(ctx, tx, userID)
	if err != nil {
		return err
	}
	if err = acc.AddMoney(money); err != nil {
		return err
	}
	if _, err := tx.Exec(
		ctx,
		"UPDATE accounts SET balance = $1 WHERE user_id = $2",
		acc.GetBalance(),
		acc.GetUserID(),
	); err != nil {
		return err
	}
	err = tx.Commit(ctx)
	return err
}

func (repo *PostgresPaymentRepository) DeleteAccount(
	ctx context.Context,
	userID string,
) error {
	result, err := repo.pool.Exec(
		ctx,
		"DELETE FROM accounts WHERE user_id = $1",
		userID,
	)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ports.ErrAccountNotFound
	}
	return nil
}

func (repo *PostgresPaymentRepository) GetAccountBalance(
	ctx context.Context,
	userID string) (entities.Money, error) {
	var balance entities.Money

	err := repo.pool.QueryRow(
		ctx,
		"SELECT balance FROM accounts WHERE user_id = $1",
		userID,
	).Scan(&balance)

	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ports.ErrAccountNotFound
	}

	return balance, err
}

func getAccountForUpdate(
	ctx context.Context,
	tx pgx.Tx,
	userID string,
) (*entities.Account, error) {
	var balance entities.Money

	err := tx.QueryRow(
		ctx,
		"SELECT balance FROM accounts WHERE user_id = $1 FOR UPDATE",
		userID,
	).Scan(&balance)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ports.ErrAccountNotFound
		}
		return nil, err
	}

	return entities.NewAccount(userID, balance)
}
