package api

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/adesh33UIUC/terrawatch/internal/nasa"
)

type EventStore interface {
	ListEvents(ctx context.Context) ([]nasa.Event, error)
}

func EventsHandler(eventStore EventStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		events, err := eventStore.ListEvents(r.Context())
		if err != nil {
			log.Printf("Failed to retrieve stored events: %v", err)
			http.Error(w, "Failed to retrieve environmental events", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(events); err != nil {
			log.Printf("Failed to encode events response: %v", err)
		}
	}
}
