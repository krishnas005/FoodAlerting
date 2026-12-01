package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"foodalert/internal/config"
	"foodalert/internal/database"
	"foodalert/internal/notify"
)

func main() {
	if err := run(); err != nil {
		slog.Error("worker stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg := config.Load(".env")
	if err := cfg.ValidateWorker(); err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := database.Migrate(ctx, db); err != nil {
		return err
	}
	if err := notify.EnsureTopic(ctx, cfg.KafkaBrokers, cfg.KafkaTopic); err != nil {
		return err
	}
	publisher := notify.NewKafkaPublisher(cfg.KafkaBrokers, cfg.KafkaTopic)
	defer publisher.Close()

	var sender notify.Sender = &notify.MockSender{}
	if cfg.EmailProvider == "resend" {
		sender = notify.NewResend(cfg.ResendAPIKey, cfg.EmailFrom)
	}

	var wg sync.WaitGroup
	start := func(loop func()) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			loop()
		}()
	}
	start(func() {
		repeat(ctx, "outbox publisher", func() (bool, error) {
			n, err := notify.PublishPending(ctx, db, publisher)
			return n > 0, err
		})
	})
	start(func() {
		notify.Consume(ctx, db, cfg.KafkaBrokers, cfg.KafkaGroup, cfg.KafkaTopic, cfg.AppBaseURL)
	})
	start(func() {
		repeat(ctx, "email processor", func() (bool, error) { return notify.ProcessNext(ctx, db, sender) })
	})

	slog.Info("worker started", "email_provider", cfg.EmailProvider)
	<-ctx.Done()
	slog.Info("shutting down")
	wg.Wait()
	return nil
}

func repeat(ctx context.Context, name string, step func() (bool, error)) {
	for ctx.Err() == nil {
		busy, err := step()
		delay := time.Second
		if err != nil && ctx.Err() == nil {
			slog.Error(name+" failed", "error", err)
			delay = 3 * time.Second
		} else if busy {
			continue
		}
		select {
		case <-ctx.Done():
		case <-time.After(delay):
		}
	}
}
