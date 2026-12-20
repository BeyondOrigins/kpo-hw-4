package entities

import (
	"math"
)

type Money int64

type Account struct {
	userID  string
	balance Money
}

func NewAccount(userID string, balance Money) (*Account, error) {
	if balance < 0 {
		return nil, ErrNegMoneyAmount
	}
	return &Account{
		userID:  userID,
		balance: balance,
	}, nil
}

func (acc *Account) AddMoney(money Money) error {
	if money < 0 {
		return ErrNegMoneyAmount
	}
	if money > Money(math.MaxInt64)-acc.balance {
		return ErrBalanceOverflow
	}
	acc.balance += money
	return nil
}

func (acc *Account) DeductMoney(money Money) error {
	if money < 0 {
		return ErrNegMoneyAmount
	}
	if money > acc.balance {
		return ErrNotEnoughMoney
	}
	acc.balance -= money
	return nil
}

func (acc *Account) GetBalance() Money {
	return acc.balance
}

func (acc *Account) GetUserID() string {
	return acc.userID
}
