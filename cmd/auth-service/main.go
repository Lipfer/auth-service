package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/Lipfer/auth-service/internal/config"
	"github.com/Lipfer/auth-service/internal/database"
	"github.com/Lipfer/auth-service/internal/handler"
	"github.com/joho/godotenv"
)

func run() error {
	err := godotenv.Load()
	if err != nil {
		log.Println("Error loading .env file, proceeding with environment variables")
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	pool, err := database.NewPool(ctx, cfg.DSN())
	cancel()
	if err != nil {
		return err
	}
	log.Println("Successfully connected to PostgreSQL")
	defer pool.Close()

	http.HandleFunc("GET /health", handler.HealthHandler)
	return http.ListenAndServe(":"+cfg.Port, nil)
}

func main() {
	if err := run(); err != nil {
		log.Fatalf("Application error: %v", err)
	}
}
