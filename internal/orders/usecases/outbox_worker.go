package usecases

import (
	"context"
	"encoding/json"
	"hw-4/internal/orders/ports"
	"log"
	"time"
)

func (app *App) RunOutboxWorker(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			messages, err := app.outbox.GetPending(ctx)
			if err != nil {
				log.Println(err)
				continue
			}

			for _, message := range messages {
				if ctx.Err() != nil {
					return
				}
				var command ports.PaymentCommand
				if err := json.Unmarshal(message.Payload, &command); err != nil {
					log.Println(err)
					continue
				}

				if err := app.broker.Publish(ctx, command); err != nil {
					log.Println(err)
					continue
				}
				if err := app.outbox.MarkPublished(ctx, message.ID); err != nil {
					log.Printf("failed to mark message %s: %v", message.ID, err)
				}
			}
		}
	}
}
