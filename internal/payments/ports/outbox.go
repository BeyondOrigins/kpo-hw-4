package ports

import "hw-4/internal/id"

type OutboxEvent struct {
	EventId id.ID
	Topic   string
	Payload string
}

type OutboxRepository interface {
	GetPending() ([]OutboxEvent, error)
	MarkPublished(id id.ID) error
}
