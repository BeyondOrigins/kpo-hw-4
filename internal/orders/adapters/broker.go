package adapters

import (
	"context"
	"hw-4/internal/orders/ports"
)

type NatsBroker struct {
	consumer  *NatsMessageConsumer
	publisher *NatsMessagePublisher
}

var _ ports.Broker = (*NatsBroker)(nil)

func NewNatsBroker(
	consumer *NatsMessageConsumer,
	publisher *NatsMessagePublisher,
) *NatsBroker {
	return &NatsBroker{
		consumer:  consumer,
		publisher: publisher,
	}
}

func (broker *NatsBroker) Consume(ctx context.Context, topic string, handler ports.HandlerFunc) error {
	return broker.consumer.Consume(ctx, topic, handler)
}

func (broker *NatsBroker) Publish(ctx context.Context, command ports.PaymentCommand) error {
	return broker.publisher.Publish(ctx, command)
}
