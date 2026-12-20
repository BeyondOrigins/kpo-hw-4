package adapters

import (
	"context"
	"encoding/json"
	"hw-4/internal/orders/ports"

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
	command ports.PaymentCommand,
) error {
	payload, err := json.Marshal(command)
	if err != nil {
		return err
	}
	_, err = p.js.Publish(
		ctx,
		"payments.requested",
		payload,
		jetstream.WithMsgID(command.MessageID),
	)
	return err
}
