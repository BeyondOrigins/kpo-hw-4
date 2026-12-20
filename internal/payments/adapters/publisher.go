package adapters

import (
	"context"
	"encoding/json"
	"hw-4/internal/payments/ports"

	"github.com/nats-io/nats.go/jetstream"
)

type NatsMessagePublisher struct {
	js jetstream.JetStream
}

func NewNatsMessagePublisher(js jetstream.JetStream) *NatsMessagePublisher {
	return &NatsMessagePublisher{
		js: js,
	}
}

func (p *NatsMessagePublisher) Publish(
	ctx context.Context,
	event ports.PaymentMessage,
) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	_, err = p.js.Publish(
		ctx,
		"payments.completed",
		payload,
		jetstream.WithMsgID(event.MessageID),
	)
	return err
}
