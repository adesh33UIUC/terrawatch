package api

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/adesh33UIUC/terrawatch/internal/nasa"
)

func EventsHandler(client *nasa.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		events, err := client.FetchEvents()
		if err != nil {
			log.Printf("Failed to fetch NASA events: %v", err)
			http.Error(w, "Failed to retrieve environmental events", http.StatusBadGateway)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		if err := json.NewEncoder(w).Encode(events); err != nil {
			log.Printf("Failed to encode events response: %v", err)
		}
	}
}
