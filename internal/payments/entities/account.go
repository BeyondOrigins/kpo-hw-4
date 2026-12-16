package entities

import (
	"errors"
	"math"
)

type Money int64
type ID string

type Account struct {
	userId      ID
	moneyAmount Money
}

func NewAccount(userId ID, moneyAmount Money) (*Account, error) {
	if moneyAmount < 0 {
		return nil, errors.New("Money amount cannot be negative")
	}
	return &Account{
		userId:      userId,
		moneyAmount: moneyAmount,
	}, nil
}

func (acc *Account) AddMoney(money Money) error {
	if money < 0 {
		return errors.New("Money amount cannot be negative")
	}
	if money > Money(math.MaxInt64)-acc.moneyAmount {
		return errors.New("Balance overflow")
	}
	acc.moneyAmount += money
	return nil
}

func (acc *Account) GetMoneyAmount() Money {
	return acc.moneyAmount
}
