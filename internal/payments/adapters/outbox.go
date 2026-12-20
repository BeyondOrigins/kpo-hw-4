package adapters

import (
	"context"
	"hw-4/internal/payments/ports"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type sqlExecutor interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}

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

func (outbox *PostgresOutbox) AddMessage(ctx context.Context, message ports.OutboxMessage) error {
	return addOutboxMessage(ctx, outbox.pool, message)
}

func (outbox *PostgresOutbox) DeleteMessage(messageID string) error {
	_, err := outbox.pool.Exec(
		context.Background(),
		"DELETE FROM outbox WHERE id = $1",
		messageID,
	)
	return err
}

func addOutboxMessage(ctx context.Context, db sqlExecutor, message ports.OutboxMessage) error {
	if message.DataType == "" {
		message.DataType = "json"
	}
	if message.CreatedAt.IsZero() {
		message.CreatedAt = time.Now().UTC()
	}

	_, err := db.Exec(ctx, `
		INSERT INTO outbox (
			id, aggregate_id, idempotency_key, topic, data_type,
			payload, created_at, published_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		message.ID,
		message.AggregateID,
		message.IdempotencyKey,
		message.Topic,
		message.DataType,
		message.Payload,
		message.CreatedAt,
		message.PublishedAt,
	)
	return err
}
