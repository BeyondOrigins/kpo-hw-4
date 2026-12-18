package ports

import (
	"hw-4/internal/id"
	"hw-4/internal/payments/entities"
)

type PaymentRepository interface {
	AddAccount(acc entities.Account) error
	TopUpAccount(userId id.ID, money entities.Money) error
	DeleteAccount(userId id.ID) error
	GetAccountMoney(userId id.ID) (entities.Money, error)
}
