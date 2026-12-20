package adapters

import (
	"context"
	"hw-4/internal/payments/ports"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresInbox struct {
	pool *pgxpool.Pool
}

var _ ports.InboxRepository = (*PostgresInbox)(nil)

func NewPostgresInbox(pool *pgxpool.Pool) *PostgresInbox {
	return &PostgresInbox{
		pool: pool,
	}
}

func (inbox *PostgresInbox) AddMessage(ctx context.Context, message ports.InboxMessage) error {
	if message.DataType == "" {
		message.DataType = "json"
	}
	if message.CreatedAt.IsZero() {
		message.CreatedAt = time.Now().UTC()
	}

	_, err := inbox.pool.Exec(ctx, `
		INSERT INTO inbox (
			id, aggregate_id, idempotency_key, topic, data_type,
			payload, created_at, handled_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT DO NOTHING`,
		message.ID,
		message.AggregateID,
		message.IdempotencyKey,
		message.Topic,
		message.DataType,
		message.Payload,
		message.CreatedAt,
		message.HandledAt,
	)
	return err
}

func (inbox *PostgresInbox) GetPending(ctx context.Context) ([]ports.InboxMessage, error) {
	rows, err := inbox.pool.Query(ctx, `
		SELECT id, aggregate_id, idempotency_key, topic, data_type,
		       payload, created_at, handled_at
		FROM inbox
		WHERE handled_at IS NULL
		ORDER BY created_at, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []ports.InboxMessage
	for rows.Next() {
		var message ports.InboxMessage
		if err := rows.Scan(
			&message.ID,
			&message.AggregateID,
			&message.IdempotencyKey,
			&message.Topic,
			&message.DataType,
			&message.Payload,
			&message.CreatedAt,
			&message.HandledAt,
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

func (inbox *PostgresInbox) MarkProcessed(ctx context.Context, messageID string) error {
	return markInboxProcessed(ctx, inbox.pool, messageID)
}

func markInboxProcessed(ctx context.Context, db sqlExecutor, messageID string) error {
	result, err := db.Exec(ctx, `
		UPDATE inbox
		SET handled_at = NOW()
		WHERE id = $1 AND handled_at IS NULL`, messageID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ports.ErrInboxMessageNotPending
	}
	return nil
}
