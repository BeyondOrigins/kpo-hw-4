package ports

import (
	"context"
	"errors"
	"hw-4/internal/payments/entities"
)

var ErrAccountNotFound = errors.New("Account not found")
var ErrAccountAlreadyExists = errors.New("Account already exists")

type PaymentRepository interface {
	AddAccount(ctx context.Context, acc entities.Account) error
	TopUpAccount(ctx context.Context, userID string, money entities.Money) error
	DeleteAccount(ctx context.Context, userID string) error
	GetAccountBalance(ctx context.Context, userID string) (entities.Money, error)
}
