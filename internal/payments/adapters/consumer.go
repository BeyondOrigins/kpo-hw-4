package adapters

import (
	"context"
	"encoding/json"
	"errors"
	"hw-4/internal/payments/ports"
	"log"

	"github.com/nats-io/nats.go/jetstream"
)

type NatsMessageConsumer struct {
	js jetstream.JetStream
}

func NewNatsMessageConsumer(js jetstream.JetStream) *NatsMessageConsumer {
	return &NatsMessageConsumer{
		js: js,
	}
}

func (c *NatsMessageConsumer) Consume(
	ctx context.Context,
	topic string,
	handler ports.HandlerFunc,
) error {
	consumer, err := c.js.CreateOrUpdateConsumer(
		ctx,
		"PAYMENTS",
		jetstream.ConsumerConfig{
			Durable:       "payments-requests",
			FilterSubject: topic,
			AckPolicy:     jetstream.AckExplicitPolicy,
		},
	)
	if err != nil {
		return err
	}
	subscription, err := consumer.Consume(func(msg jetstream.Msg) {
		var command ports.PaymentCommand
		if err := json.Unmarshal(msg.Data(), &command); err != nil {
			log.Printf("decode payment command: %v", err)
			return
		}
		if err := handler(ctx, command); err != nil {
			log.Printf("handle payment command: %v", err)
			return
		}
		if err := msg.Ack(); err != nil {
			log.Printf("ack message: %v", err)
		}
	}, jetstream.ConsumeErrHandler(func(_ jetstream.ConsumeContext, err error) {
		log.Printf("consume payment command: %v", err)
	}))
	if err != nil {
		return err
	}
	defer func() {
		subscription.Stop()
		<-subscription.Closed()
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-subscription.Closed():
		if err := ctx.Err(); err != nil {
			return err
		}
		return errors.New("payment consumer stopped unexpectedly")
	}
}
