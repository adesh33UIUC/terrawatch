package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/adesh33UIUC/terrawatch/internal/database"
	"github.com/adesh33UIUC/terrawatch/internal/nasa"
	"github.com/adesh33UIUC/terrawatch/internal/store"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// Connect to PostgreSQL.
	connString := "postgres://terrawatch:terrawatch_local_dev@127.0.0.1:5433/terrawatch?sslmode=disable"

	db, err := database.Open(ctx, connString)
	if err != nil {
		return fmt.Errorf("connecting to database: %w", err)
	}
	defer db.Close()

	// Initialize the NASA API client and database store.
	nasaClient := nasa.NewClient()
	eventStore := store.New(db)

	// Fetch environmental events from NASA.
	log.Println("Fetching events from NASA EONET...")

	events, err := nasaClient.FetchEvents()
	if err != nil {
		return fmt.Errorf("fetching NASA events: %w", err)
	}

	log.Printf("Retrieved %d events from NASA.", len(events))

	// Save each event to PostgreSQL.
	var savedCount int
	var failedCount int

	for _, event := range events {
		if err := eventStore.UpsertEvent(ctx, event); err != nil {
			log.Printf("Failed to save event %s: %v", event.ID, err)
			failedCount++
			continue
		}

		savedCount++
	}

	log.Println("Ingestion completed.")
	log.Printf("Successfully saved: %d", savedCount)
	log.Printf("Failed: %d", failedCount)

	if failedCount > 0 {
		return fmt.Errorf("ingestion completed with %d failed events", failedCount)
	}

	return nil
}
