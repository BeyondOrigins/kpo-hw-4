package usecases

import "hw-4/internal/payments/entities"

func CreateAccount(userId entities.ID) error {
	return nil
}

func TopUpAccount(userId entities.ID, money entities.Money) error {
	return nil
}

func ViewBalance(userId entities.ID) (entities.Money, error) {
	return 0, nil
}
