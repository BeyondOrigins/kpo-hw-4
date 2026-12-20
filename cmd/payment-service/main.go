package main

import (
	"context"
	"errors"
	"fmt"
	"hw-4/internal/payments/adapters"
	"hw-4/internal/payments/usecases"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

func retry(ctx context.Context, fn func() error) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		err := fn()
		if err == nil {
			return nil
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		log.Println(err)

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()
	startupCtx, cancelStartup := context.WithTimeout(ctx, 30*time.Second)
	defer cancelStartup()

	// подключение БД
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return fmt.Errorf("create PostgreSQL pool: %w", err)
	}
	defer pool.Close()

	if err := retry(startupCtx, func() error {
		return pool.Ping(startupCtx)
	}); err != nil {
		return fmt.Errorf("connect to PostgreSQL: %w", err)
	}

	// подключение брокера
	var nc *nats.Conn

	if err := retry(startupCtx, func() error {
		var err error
		nc, err = nats.Connect(
			os.Getenv("NATS_URL"),
			nats.Timeout(2*time.Second),
			nats.MaxReconnects(-1),
		)
		return err
	}); err != nil {
		return fmt.Errorf("connect to NATS: %w", err)
	}

	defer nc.Close()

	js, err := jetstream.New(nc)
	if err != nil {
		return fmt.Errorf("create JetStream client: %w", err)
	}

	if err := retry(startupCtx, func() error {
		_, err := js.CreateOrUpdateStream(startupCtx, jetstream.StreamConfig{
			Name:     "PAYMENTS",
			Subjects: []string{"payments.requested", "payments.completed"},
			Storage:  jetstream.FileStorage,
		})
		return err
	}); err != nil {
		return fmt.Errorf("initialize PAYMENTS stream: %w", err)
	}
	cancelStartup()

	repo := adapters.NewPostgresPaymentRepository(pool)
	outbox := adapters.NewPostgresOutbox(pool)
	inbox := adapters.NewPostgresInbox(pool)
	consumer := adapters.NewNatsMessageConsumer(js)
	publisher := adapters.NewNatsMessagePublisher(js)
	broker := adapters.NewNatsBroker(consumer, publisher)
	uow := adapters.NewPostgresUnitOfWork(pool)

	app := usecases.NewApp(
		repo,
		outbox,
		inbox,
		broker,
		uow,
	)

	var workers sync.WaitGroup
	workers.Go(func() {
		app.RunInboxWorker(ctx)
	})
	workers.Go(func() {
		app.RunOutboxWorker(ctx)
	})
	workers.Go(func() {
		_ = retry(ctx, func() error {
			return broker.Consume(ctx, "payments.requested", app.HandleMessage)
		})
	})

	handler := adapters.NewPaymentHTTPHandler(app)
	server := &http.Server{
		Addr:    ":8080",
		Handler: handler.Routes(),
	}

	shutdownDone := make(chan error, 1)
	go func() {
		<-ctx.Done()
		shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelShutdown()

		err := server.Shutdown(shutdownCtx)
		if err != nil {
			err = errors.Join(err, server.Close())
		}
		shutdownDone <- err
	}()

	serveErr := server.ListenAndServe()
	stop()
	shutdownErr := <-shutdownDone
	workers.Wait()

	if errors.Is(serveErr, http.ErrServerClosed) {
		serveErr = nil
	}
	return errors.Join(serveErr, shutdownErr)
}
