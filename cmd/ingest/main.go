package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/adesh33UIUC/terrawatch/internal/database"
	"github.com/adesh33UIUC/terrawatch/internal/ingest"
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

	connString := "postgres://terrawatch:terrawatch_local_dev@127.0.0.1:5433/terrawatch?sslmode=disable"

	db, err := database.Open(ctx, connString)
	if err != nil {
		return fmt.Errorf("connecting to database: %w", err)
	}
	defer db.Close()

	nasaClient := nasa.NewClient()
	eventStore := store.New(db)

	ingestService := ingest.NewService(
		nasaClient,
		eventStore,
		ingest.DefaultWorkerCount,
	)

	log.Println("Starting TerraWatch ingestion...")

	result, err := ingestService.RunOnce(ctx)
	if err != nil {
		log.Printf(
			"Ingestion finished with errors: fetched=%d saved=%d failed=%d",
			result.Fetched,
			result.Saved,
			result.Failed,
		)
		return err
	}

	log.Printf(
		"Ingestion completed: fetched=%d saved=%d failed=%d",
		result.Fetched,
		result.Saved,
		result.Failed,
	)

	return nil
}
