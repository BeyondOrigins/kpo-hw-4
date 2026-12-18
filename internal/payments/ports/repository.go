package ports

import (
	"context"
	"hw-4/internal/payments/entities"
)

type PaymentRepository interface {
	AddAccount(ctx context.Context, acc entities.Account) error
	TopUpAccount(ctx context.Context, userID string, money entities.Money) error
	DeleteAccount(ctx context.Context, userID string) error
	GetAccountMoney(ctx context.Context, userID string) (entities.Money, error)
	DeductMoney(ctx context.Context, userID string, money entities.Money) error
}
