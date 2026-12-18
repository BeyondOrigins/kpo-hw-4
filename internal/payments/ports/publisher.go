package ports

import "context"

type MessagePublisher interface {
	Publish(ctx context.Context, event OutboxEvent) error
}
