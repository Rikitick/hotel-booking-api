package events

import (
	"context"
	"errors"
	"log"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/segmentio/kafka-go"
)

type publisher interface {
	WriteMessages(context.Context, ...kafka.Message) error
}

func publishOne(ctx context.Context, pool *pgxpool.Pool, w publisher) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		const next = `SELECT id, booking_id,
			(payload || jsonb_build_object('event_id',id))::text
			FROM booking_outbox WHERE published_at IS NULL
			ORDER BY id LIMIT 1 FOR UPDATE`
		var id, bookingID int64
		var body string
		if err := tx.QueryRow(ctx, next).Scan(&id, &bookingID, &body); err != nil {
			return err
		}
		err := w.WriteMessages(ctx, kafka.Message{
			Key:   []byte(strconv.FormatInt(bookingID, 10)),
			Value: []byte(body),
		})
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "UPDATE booking_outbox SET published_at=now() WHERE id=$1", id)
		return err
	})
}

func Run(ctx context.Context, pool *pgxpool.Pool) {
	w := &kafka.Writer{
		Addr:         kafka.TCP(Broker()),
		Topic:        Topic,
		Balancer:     &kafka.Hash{},
		RequiredAcks: kafka.RequireAll,
		BatchSize:    1,
		MaxAttempts:  2,
		WriteTimeout: 4 * time.Second,
	}
	defer w.Close()
	for ctx.Err() == nil {
		attempt, cancel := context.WithTimeout(ctx, 10*time.Second)
		err := publishOne(attempt, pool, w)
		cancel()
		if err == nil {
			continue
		}
		delay := time.Second
		if !errors.Is(err, pgx.ErrNoRows) {
			log.Printf("Kafka publish failed, will retry: %v", err)
			delay = 5 * time.Second
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
	}
}
