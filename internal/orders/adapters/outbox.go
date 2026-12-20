package adapters

import (
	"context"
	"hw-4/internal/orders/ports"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresOutbox struct {
	pool *pgxpool.Pool
}

var _ ports.OutboxRepository = (*PostgresOutbox)(nil)

func NewPostgresOutbox(pool *pgxpool.Pool) *PostgresOutbox {
	return &PostgresOutbox{
		pool: pool,
	}
}

func (outbox *PostgresOutbox) GetPending(ctx context.Context) ([]ports.OutboxMessage, error) {
	rows, err := outbox.pool.Query(ctx, `
		SELECT id, aggregate_id, idempotency_key, topic, data_type,
		       payload, created_at, published_at
		FROM outbox
		WHERE published_at IS NULL
		ORDER BY created_at, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []ports.OutboxMessage
	for rows.Next() {
		var message ports.OutboxMessage
		if err := rows.Scan(
			&message.ID,
			&message.AggregateID,
			&message.IdempotencyKey,
			&message.Topic,
			&message.DataType,
			&message.Payload,
			&message.CreatedAt,
			&message.PublishedAt,
		); err != nil {
			return nil, err
		}
		messages = append(messages, message)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return messages, nil
}

func (outbox *PostgresOutbox) MarkPublished(ctx context.Context, messageID string) error {
	_, err := outbox.pool.Exec(ctx, `
		UPDATE outbox
		SET published_at = NOW()
		WHERE id = $1 AND published_at IS NULL`, messageID)
	return err
}
