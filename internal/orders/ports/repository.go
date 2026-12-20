package ports

import (
	"context"
	"errors"
	"hw-4/internal/orders/entities"
)

var ErrOrderNotFound = errors.New("Order not found")

type OrderRepository interface {
	GetOrders(ctx context.Context, userID string) ([]entities.Order, error)
	GetOrderStatus(ctx context.Context, userID string, orderID string) (entities.OrderStatus, error)
	UpdateOrderStatus(
		ctx context.Context,
		userID string,
		orderID string,
		amount entities.Money,
		status entities.OrderStatus,
	) error
}
