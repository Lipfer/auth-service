package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type HealthResponse struct {
	Status string `json:"status"`
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	checkHealth := HealthResponse{Status: "ok"}
	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(checkHealth)
	if err != nil {
		log.Println(err)
	}
}

func main() {
	http.HandleFunc("GET /health", healthHandler)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
