package main

import (
	"log"
	"net/http"

	"github.com/Lipfer/auth-service/internal/config"
	"github.com/Lipfer/auth-service/internal/handler"
)

func main() {
	cfg := config.Load()
	http.HandleFunc("GET /health", handler.HealthHandler)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, nil))
}
