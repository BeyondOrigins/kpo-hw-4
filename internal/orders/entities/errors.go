package entities

import "errors"

var ErrNegMoneyAmount = errors.New("Money amount cannot be negative")
var ErrInvalidOrderStatus = errors.New("Invalid order status")
var ErrInvalidStatusTransition = errors.New("Order status cannot be changed after payment")
