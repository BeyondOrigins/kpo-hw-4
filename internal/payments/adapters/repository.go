package adapters

import (
	"context"
	"hw-4/internal/payments/entities"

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
	return nil
}

func (repo *PostgresPaymentRepository) TopUpAccount(
	ctx context.Context,
	userID string,
	money entities.Money,
) error {
	return nil
}

func (repo *PostgresPaymentRepository) DeleteAccount(
	ctx context.Context,
	userID string,
) error {
	return nil
}

func (repo *PostgresPaymentRepository) GetAccountMoney(
	ctx context.Context,
	userID string) (entities.Money, error) {
	var balance entities.Money

	err := repo.pool.QueryRow(
		ctx,
		"SELECT balance FROM accounts WHERE user_id = $1",
		userID,
	).Scan(&balance)

	return balance, err
}
