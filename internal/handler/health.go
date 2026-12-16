package handler

import (
	"encoding/json"
	"log"
	"net/http"
)

type HealthResponse struct {
	Status string `json:"status"`
}

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	checkHealth := HealthResponse{Status: "ok"}
	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(checkHealth)
	if err != nil {
		log.Println(err)
	}
}
