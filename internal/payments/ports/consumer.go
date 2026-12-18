package ports

import (
	"context"
	"hw-4/internal/id"
)

type Event struct {
	EventID id.ID
	Payload []byte
	Topic   string
}

type HandlerFunc func(context.Context, Event) error

type MessageConsumer interface {
	Consume(
		ctx context.Context,
		topic string,
		handler HandlerFunc,
	) error
}
