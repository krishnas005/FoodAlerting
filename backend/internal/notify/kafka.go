package notify

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/segmentio/kafka-go"
)

type RestockEvent struct {
	EventID      string    `json:"event_id"`
	ItemID       string    `json:"item_id"`
	RestaurantID string    `json:"restaurant_id"`
	ItemVersion  int       `json:"item_version"`
	OccurredAt   time.Time `json:"occurred_at"`
}

type Publisher interface {
	Publish(ctx context.Context, event RestockEvent) error
}

type KafkaPublisher struct{ writer *kafka.Writer }

func NewKafkaPublisher(brokers []string, topic string) *KafkaPublisher {
	return &KafkaPublisher{&kafka.Writer{
		Addr: kafka.TCP(brokers...), Topic: topic, Balancer: &kafka.Hash{},
		RequiredAcks: kafka.RequireAll, BatchTimeout: 10 * time.Millisecond,
	}}
}

func (p *KafkaPublisher) Publish(ctx context.Context, e RestockEvent) error {
	value, err := json.Marshal(e)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return p.writer.WriteMessages(ctx, kafka.Message{Key: []byte(e.ItemID), Value: value})
}

func (p *KafkaPublisher) Close() { _ = p.writer.Close() }

// Rows are marked only after Kafka acks. A crash in between resends, which is fine.
func PublishPending(ctx context.Context, db *pgxpool.Pool, publisher Publisher) (published int, err error) {
	for published < 100 {
		done := false
		err = pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
			var e RestockEvent
			err := tx.QueryRow(ctx, `
				SELECT o.id, o.item_id, m.restaurant_id, o.item_version, o.created_at
				FROM outbox_events o JOIN menu_items m ON m.id = o.item_id
				WHERE o.published_at IS NULL
				ORDER BY o.created_at, o.id LIMIT 1 FOR UPDATE OF o SKIP LOCKED`).
				Scan(&e.EventID, &e.ItemID, &e.RestaurantID, &e.ItemVersion, &e.OccurredAt)
			if errors.Is(err, pgx.ErrNoRows) {
				done = true
				return nil
			}
			if err != nil {
				return err
			}
			if err := publisher.Publish(ctx, e); err != nil {
				return err
			}
			_, err = tx.Exec(ctx, `UPDATE outbox_events SET published_at = now() WHERE id = $1`, e.EventID)
			return err
		})
		if err != nil || done {
			break
		}
		published++
	}
	return published, err
}

func EnsureTopic(ctx context.Context, brokers []string, topic string) error {
	client := &kafka.Client{Addr: kafka.TCP(brokers...), Timeout: 10 * time.Second}
	res, err := client.CreateTopics(ctx, &kafka.CreateTopicsRequest{
		Topics: []kafka.TopicConfig{{Topic: topic, NumPartitions: 1, ReplicationFactor: 1}},
	})
	if err != nil {
		return err
	}
	if err := res.Errors[topic]; err != nil && !errors.Is(err, kafka.TopicAlreadyExists) {
		return err
	}
	return nil
}

// Commit the offset only after the database commit.
func Consume(ctx context.Context, db *pgxpool.Pool, brokers []string, group, topic, appBaseURL string) {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: brokers, GroupID: group, Topic: topic,
		StartOffset: kafka.FirstOffset, MaxWait: 500 * time.Millisecond,
	})
	defer reader.Close()

	for ctx.Err() == nil {
		message, err := reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() == nil {
				slog.Warn("kafka fetch failed", "error", err)
				pause(ctx, 2*time.Second)
			}
			continue
		}
		for ctx.Err() == nil {
			created, err := HandleMessage(ctx, db, message.Value, appBaseURL)
			if err == nil {
				slog.Info("restock event handled", "offset", message.Offset, "jobs", created)
				if err := reader.CommitMessages(ctx, message); err != nil {
					slog.Warn("offset commit failed", "error", err)
				}
				break
			}
			slog.Error("could not process message; retrying", "offset", message.Offset, "error", err)
			pause(ctx, 2*time.Second)
		}
	}
}

func pause(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}
