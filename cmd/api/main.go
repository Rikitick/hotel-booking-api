package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"

	"github.com/Rikitick/hotel-booking-api/internal/database"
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

	srv := server.NewServer(addr, pool)

	log.Printf("Server started on %s", addr)

	if err := srv.Run(); err != nil {
		log.Printf("Server error: %v", err)
	}
}
