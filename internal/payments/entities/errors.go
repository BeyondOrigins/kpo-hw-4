package entities

import "errors"

var ErrNotEnoughMoney = errors.New("Not enough money")
var ErrNegMoneyAmount = errors.New("Money amount cannot be negative")
var ErrBalanceOverflow = errors.New("Balance overflow")
