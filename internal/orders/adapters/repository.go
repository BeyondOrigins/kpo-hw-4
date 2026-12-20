package adapters

import (
	"context"
	"errors"
	"hw-4/internal/orders/entities"
	"hw-4/internal/orders/ports"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresOrderRepository struct {
	pool *pgxpool.Pool
}

var _ ports.OrderRepository = (*PostgresOrderRepository)(nil)

func NewPostgresOrderRepository(pool *pgxpool.Pool) *PostgresOrderRepository {
	return &PostgresOrderRepository{
		pool: pool,
	}
}

func (repo *PostgresOrderRepository) GetOrders(
	ctx context.Context,
	userID string,
) ([]entities.Order, error) {
	rows, err := repo.pool.Query(ctx, `
		SELECT id, amount, description, status
		FROM orders
		WHERE user_id = $1
		ORDER BY id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := make([]entities.Order, 0)
	for rows.Next() {
		var id, description string
		var amount entities.Money
		var status entities.OrderStatus

		if err := rows.Scan(&id, &amount, &description, &status); err != nil {
			return nil, err
		}
		order, err := entities.NewOrder(id, userID, amount, description, status)
		if err != nil {
			return nil, err
		}
		orders = append(orders, *order)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return orders, nil
}

func (repo *PostgresOrderRepository) GetOrderStatus(
	ctx context.Context,
	userID string,
	orderID string,
) (entities.OrderStatus, error) {
	var status entities.OrderStatus
	err := repo.pool.QueryRow(ctx,
		"SELECT status FROM orders WHERE id = $1 AND user_id = $2",
		orderID,
		userID,
	).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ports.ErrOrderNotFound
	}
	return status, err
}

func (repo *PostgresOrderRepository) UpdateOrderStatus(
	ctx context.Context,
	userID string,
	orderID string,
	amount entities.Money,
	status entities.OrderStatus,
) error {
	return pgx.BeginFunc(ctx, repo.pool, func(tx pgx.Tx) error {
		var description string
		var currentStatus entities.OrderStatus
		err := tx.QueryRow(ctx, `
			SELECT description, status FROM orders
			WHERE id = $1 AND user_id = $2 AND amount = $3
			FOR UPDATE`, orderID, userID, amount,
		).Scan(&description, &currentStatus)
		if errors.Is(err, pgx.ErrNoRows) {
			return ports.ErrOrderNotFound
		}
		if err != nil {
			return err
		}

		order, err := entities.NewOrder(orderID, userID, amount, description, currentStatus)
		if err != nil {
			return err
		}
		if err := order.ChangeStatus(status); err != nil {
			return err
		}
		if order.GetStatus() == currentStatus {
			return nil
		}

		_, err = tx.Exec(ctx,
			"UPDATE orders SET status = $1 WHERE id = $2",
			order.GetStatus(),
			order.GetID(),
		)
		return err
	})
}
