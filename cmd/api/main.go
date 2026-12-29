package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"

	"github.com/Rikitick/hotel-booking-api/internal/database"
	"github.com/Rikitick/hotel-booking-api/internal/events"
	"github.com/Rikitick/hotel-booking-api/internal/server"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file loaded")
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	addr := os.Getenv("SERVER_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	pool, err := database.NewPostgres(ctx, databaseURL)
	cancel()

	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	log.Println("Successfully connected to PostgreSQL")

	var cache *redis.Client
	if raw := os.Getenv("REDIS_URL"); raw != "" {
		opts, err := redis.ParseURL(raw)
		if err != nil {
			log.Fatal("invalid REDIS_URL")
		}
		opts.DialTimeout = 300 * time.Millisecond
		opts.ReadTimeout = 300 * time.Millisecond
		opts.WriteTimeout = 300 * time.Millisecond
		opts.MaxRetries = -1
		opts.ContextTimeoutEnabled = true
		cache = redis.NewClient(opts)
		defer cache.Close()
	}

	worker, stop := context.WithCancel(context.Background())
	defer stop()
	go events.Run(worker, pool)

	srv := server.NewServerWithCache(addr, pool, cache)

	log.Printf("Server started on %s", addr)

	if err := srv.Run(); err != nil {
		log.Printf("Server error: %v", err)
	}
}
