package main

import (
	"log"
	"net/http"

	"github.com/Lipfer/auth-service/internal/handler"
)

func main() {
	http.HandleFunc("GET /health", handler.HealthHandler)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
