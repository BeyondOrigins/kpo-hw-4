package entities

import (
	"errors"
	"math"
)

type Money int64

type Account struct {
	userID  string
	balance Money
}

func NewAccount(userID string, balance Money) (*Account, error) {
	if balance < 0 {
		return nil, errors.New("Money amount cannot be negative")
	}
	return &Account{
		userID:  userID,
		balance: balance,
	}, nil
}

func (acc *Account) AddMoney(money Money) error {
	if money < 0 {
		return errors.New("Money amount cannot be negative")
	}
	if money > Money(math.MaxInt64)-acc.balance {
		return errors.New("Balance overflow")
	}
	acc.balance += money
	return nil
}

func (acc *Account) DeductMoney(money Money) error {
	if money < 0 {
		return errors.New("Money amount cannot be negative")
	}
	if money > acc.balance {
		return errors.New("Not enough money")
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
