package entities

import (
	"errors"
	"math"
)

type Money int64

type Account struct {
	userID      string
	moneyAmount Money
}

func NewAccount(userID string, moneyAmount Money) (*Account, error) {
	if moneyAmount < 0 {
		return nil, errors.New("Money amount cannot be negative")
	}
	return &Account{
		userID:      userID,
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

func (acc *Account) Debit(money Money) error {
	if money < 0 {
		return errors.New("Money amount cannot be negative")
	}
	if money > acc.moneyAmount {
		return errors.New("Not enough money")
	}
	acc.moneyAmount -= money
	return nil
}

func (acc *Account) GetMoneyAmount() Money {
	return acc.moneyAmount
}

func (acc *Account) GetUserID() string {
	return acc.userID
}
