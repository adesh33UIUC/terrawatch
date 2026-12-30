package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/adesh33UIUC/terrawatch/internal/api"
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
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	connString := "postgres://terrawatch:terrawatch_local_dev@127.0.0.1:5433/terrawatch?sslmode=disable"

	db, err := database.Open(ctx, connString)
	if err != nil {
		return err
	}
	defer db.Close()

	nasaClient := nasa.NewClient()
	eventStore := store.New(db)

	ingestService := ingest.NewService(
		nasaClient,
		eventStore,
		ingest.DefaultWorkerCount,
	)

	scheduler := ingest.NewScheduler(
		ingestService,
		ingest.DefaultPollInterval,
	)

	// Run the ingestion scheduler in the background.
	schedulerDone := make(chan struct{})

	go func() {
		defer close(schedulerDone)

		if err := scheduler.Run(ctx); err != nil &&
			!errors.Is(err, context.Canceled) {
			log.Printf("Ingestion scheduler error: %v", err)
		}
	}()

	// Set up HTTP routes.
	mux := http.NewServeMux()
	mux.HandleFunc("/health", api.HealthHandler)
	mux.HandleFunc("/api/events", api.EventsHandler(eventStore))

	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErrors := make(chan error, 1)

	go func() {
		log.Println("TerraWatch server starting on :8080")

		if err := server.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	// Wait for shutdown signal or HTTP server failure.
	var runErr error

	select {
	case <-ctx.Done():
		log.Println("Shutdown signal received")

	case runErr = <-serverErrors:
		log.Printf("HTTP server error: %v", runErr)
		stop()
	}

	// Gracefully shut down the HTTP server.
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Graceful HTTP shutdown failed: %v", err)

		if closeErr := server.Close(); closeErr != nil {
			log.Printf("HTTP server close failed: %v", closeErr)
		}
	}

	// Wait for the ingestion scheduler and its current cycle to stop.
	<-schedulerDone

	log.Println("TerraWatch stopped")

	return runErr
}
