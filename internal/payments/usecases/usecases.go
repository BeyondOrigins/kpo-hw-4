package usecases

import (
	"hw-4/internal/id"
	"hw-4/internal/payments/entities"
	"hw-4/internal/payments/ports"
)

type App struct {
	repo      ports.PaymentRepository
	outbox    ports.OutboxRepository
	inbox     ports.InboxRepository
	publisher ports.MessagePublisher
	consumer  ports.MessageConsumer
}

func NewApp(
	repo ports.PaymentRepository,
	outbox ports.OutboxRepository,
	inbox ports.InboxRepository,
	publisher ports.MessagePublisher,
	consumer ports.MessageConsumer,
) *App {
	return &App{
		repo:      repo,
		outbox:    outbox,
		inbox:     inbox,
		publisher: publisher,
		consumer:  consumer,
	}
}

func (app *App) CreateAccount(userID id.ID) error {
	return nil
}

func (app *App) TopUpAccount(userID id.ID, money entities.Money) error {
	return nil
}

func (app *App) ViewBalance(userID id.ID) (entities.Money, error) {
	return 0, nil
}
