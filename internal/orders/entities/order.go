package entities

type Money int64

type OrderStatus string

const (
	StatusNew       OrderStatus = "NEW"
	StatusFinished  OrderStatus = "FINISHED"
	StatusCancelled OrderStatus = "CANCELLED"
)

type Order struct {
	id          string
	userID      string
	amount      Money
	description string
	status      OrderStatus
}

func NewOrder(
	id string,
	userID string,
	amount Money,
	description string,
	status OrderStatus,
) (*Order, error) {
	if amount < 0 {
		return nil, ErrNegMoneyAmount
	}
	if status != StatusNew && status != StatusFinished && status != StatusCancelled {
		return nil, ErrInvalidOrderStatus
	}
	return &Order{
		id:          id,
		userID:      userID,
		amount:      amount,
		description: description,
		status:      status,
	}, nil
}

func (order *Order) ChangeStatus(status OrderStatus) error {
	if status != StatusFinished && status != StatusCancelled {
		return ErrInvalidOrderStatus
	}
	if order.status == status {
		return nil
	}
	if order.status != StatusNew {
		return ErrInvalidStatusTransition
	}
	order.status = status
	return nil
}

func (order *Order) GetID() string {
	return order.id
}

func (order *Order) GetUserID() string {
	return order.userID
}

func (order *Order) GetAmount() Money {
	return order.amount
}

func (order *Order) GetDescription() string {
	return order.description
}

func (order *Order) GetStatus() OrderStatus {
	return order.status
}
