package usecases

import (
	"hw-4/internal/payments/entities"
	"hw-4/internal/payments/ports"
)

type App struct {
	repo   ports.PaymentRepository
	outbox ports.OutboxRepository
	inbox  ports.InboxRepository
	broker ports.Broker
	uow    ports.UnitOfWork
}

func NewApp(
	repo ports.PaymentRepository,
	outbox ports.OutboxRepository,
	inbox ports.InboxRepository,
	broker ports.Broker,
	uow ports.UnitOfWork,
) *App {
	return &App{
		repo:   repo,
		outbox: outbox,
		inbox:  inbox,
		broker: broker,
		uow:    uow,
	}
}

func (app *App) CreateAccount(userID string) error {
	return nil
}

func (app *App) TopUpAccount(userID string, money entities.Money) error {
	return nil
}

func (app *App) ViewBalance(userID string) (entities.Money, error) {
	return 0, nil
}
