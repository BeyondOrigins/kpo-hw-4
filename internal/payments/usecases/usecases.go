package usecases

import (
	"context"
	"encoding/json"
	"errors"
	"hw-4/internal/payments/entities"
	"hw-4/internal/payments/ports"
	"time"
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

func (app *App) CreateAccount(ctx context.Context, userID string) error {
	acc, _ := entities.NewAccount(userID, 0)
	err := app.repo.AddAccount(ctx, *acc)
	return err
}

func (app *App) TopUpAccount(ctx context.Context, userID string, money entities.Money) error {
	return app.repo.TopUpAccount(ctx, userID, money)
}

func (app *App) ViewBalance(ctx context.Context, userID string) (entities.Money, error) {
	return app.repo.GetAccountBalance(ctx, userID)
}

func (app *App) HandleMessage(
	ctx context.Context,
	command ports.PaymentCommand,
) error {
	payload, err := json.Marshal(command)
	if err != nil {
		return err
	}
	msg := ports.InboxMessage{
		ID:             command.MessageID,
		AggregateID:    command.OrderID,
		IdempotencyKey: command.IdempotencyKey,
		Topic:          "payments.requested",
		DataType:       "json",
		Payload:        payload,
		CreatedAt:      time.Now(),
		HandledAt:      nil,
	}
	return app.inbox.AddMessage(ctx, msg)
}

func (app *App) ProcessPayment(
	ctx context.Context,
	command ports.PaymentCommand,
) error {
	err := app.uow.Run(ctx, func(tx ports.PaymentTransaction) error {
		if err := tx.MarkProcessed(ctx, command.MessageID); err != nil {
			return err
		}

		status := "FINISHED"

		if err := tx.DeductMoney(ctx, command.UserID, command.Amount); err != nil {
			if errors.Is(err, entities.ErrNotEnoughMoney) ||
				errors.Is(err, ports.ErrAccountNotFound) ||
				errors.Is(err, entities.ErrNegMoneyAmount) {
				status = "CANCELLED"
			} else {
				return err
			}
		}

		event := ports.PaymentMessage{
			MessageID:      "payment-result:" + command.OrderID,
			OrderID:        command.OrderID,
			UserID:         command.UserID,
			Amount:         command.Amount,
			IdempotencyKey: command.IdempotencyKey,
			OccuredAt:      time.Now().UTC(),
			Status:         status,
		}

		payload, err := json.Marshal(event)
		if err != nil {
			return err
		}

		return tx.AddOutboxMessage(ctx, ports.OutboxMessage{
			ID:             event.MessageID,
			AggregateID:    event.OrderID,
			IdempotencyKey: event.IdempotencyKey,
			Topic:          "payments.completed",
			DataType:       "json",
			Payload:        payload,
		})
	})

	if errors.Is(err, ports.ErrInboxMessageNotPending) {
		return nil
	}

	return err
}
