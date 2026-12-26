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
)

func main() {
	// Create the HTTP router.
	mux := http.NewServeMux()
	mux.HandleFunc("/health", api.HealthHandler)

	// Configure the HTTP server.
	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Listen for interrupt and termination signals.
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// Start the HTTP server in a separate goroutine.
	go func() {
		log.Println("TerraWatch server starting on :8080")

		err := server.ListenAndServe()

		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	// Wait until a termination signal is received.
	<-ctx.Done()

	log.Println("Shutdown signal received")

	// Allow active requests to finish within 10 seconds.
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Graceful shutdown failed: %v", err)

		if closeErr := server.Close(); closeErr != nil {
			log.Printf("Server close failed: %v", closeErr)
		}
	}

	log.Println("TerraWatch server stopped")
}
