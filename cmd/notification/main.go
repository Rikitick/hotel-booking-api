package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/segmentio/kafka-go"

	"github.com/Rikitick/hotel-booking-api/internal/events"
)

func consume(ctx context.Context) error {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     []string{events.Broker()},
		Topic:       events.Topic,
		GroupID:     "hotel-notification-v1",
		StartOffset: kafka.FirstOffset,
	})
	defer reader.Close()
	for {
		msg, err := reader.FetchMessage(ctx)
		if err != nil {
			return err
		}
		var event events.Event
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			return err
		}
		text, err := event.Message()
		if err != nil {
			return err
		}
		log.Printf("event=%d to=%q message=%q", event.ID, event.Email, text)
		if err := reader.CommitMessages(ctx, msg); err != nil {
			return err
		}
	}
}

func main() {
	_ = godotenv.Load()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := consume(ctx); err != nil && ctx.Err() == nil {
		log.Fatal(err)
	}
}
