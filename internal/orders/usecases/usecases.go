package usecases

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"hw-4/internal/orders/entities"
	"hw-4/internal/orders/ports"
	"time"
)

type App struct {
	repo   ports.OrderRepository
	outbox ports.OutboxRepository
	broker ports.Broker
	uow    ports.UnitOfWork
}

func NewApp(
	repo ports.OrderRepository,
	outbox ports.OutboxRepository,
	broker ports.Broker,
	uow ports.UnitOfWork,
) *App {
	return &App{
		repo:   repo,
		outbox: outbox,
		broker: broker,
		uow:    uow,
	}
}

func (app *App) CreateOrder(
	ctx context.Context,
	userID string,
	amount entities.Money,
	description string,
) (*entities.Order, error) {
	order, err := entities.NewOrder(rand.Text(), userID, amount, description, entities.StatusNew)
	if err != nil {
		return nil, err
	}

	command := ports.PaymentCommand{
		MessageID:      "payment-request:" + order.GetID(),
		IdempotencyKey: order.GetID(),
		OrderID:        order.GetID(),
		UserID:         order.GetUserID(),
		Amount:         order.GetAmount(),
	}

	payload, err := json.Marshal(command)
	if err != nil {
		return nil, err
	}

	err = app.uow.Run(ctx, func(tx ports.OrderTransaction) error {
		if err := tx.AddOrder(ctx, *order); err != nil {
			return err
		}
		return tx.AddOutboxMessage(ctx, ports.OutboxMessage{
			ID:             command.MessageID,
			AggregateID:    command.OrderID,
			IdempotencyKey: command.IdempotencyKey,
			Topic:          "payments.requested",
			DataType:       "json",
			Payload:        payload,
			CreatedAt:      time.Now().UTC(),
		})
	})
	if err != nil {
		return nil, err
	}
	return order, nil
}

func (app *App) GetOrders(ctx context.Context, userID string) ([]entities.Order, error) {
	return app.repo.GetOrders(ctx, userID)
}

func (app *App) ViewStatus(
	ctx context.Context,
	userID string,
	orderID string,
) (entities.OrderStatus, error) {
	return app.repo.GetOrderStatus(ctx, userID, orderID)
}

func (app *App) HandleMessage(ctx context.Context, message ports.PaymentMessage) error {
	return app.repo.UpdateOrderStatus(
		ctx,
		message.UserID,
		message.OrderID,
		message.Amount,
		message.Status,
	)
}
