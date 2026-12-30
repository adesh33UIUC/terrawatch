package ingest

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/adesh33UIUC/terrawatch/internal/nasa"
)

const DefaultWorkerCount = 4

// EventFetcher retrieves environmental events.
type EventFetcher interface {
	FetchEventsContext(ctx context.Context) ([]nasa.Event, error)
}

// EventStore saves environmental events.
type EventStore interface {
	UpsertEvent(ctx context.Context, event nasa.Event) error
}

type Service struct {
	client  EventFetcher
	store   EventStore
	workers int
}

type Result struct {
	Fetched int
	Saved   int
	Failed  int
}

func NewService(client EventFetcher, eventStore EventStore, workers int) *Service {
	if workers <= 0 {
		workers = DefaultWorkerCount
	}

	return &Service{
		client:  client,
		store:   eventStore,
		workers: workers,
	}
}

// RunOnce fetches events and processes them using a bounded worker pool.
func (s *Service) RunOnce(ctx context.Context) (Result, error) {
	var result Result

	events, err := s.client.FetchEventsContext(ctx)
	if err != nil {
		return result, fmt.Errorf("fetching NASA events: %w", err)
	}

	result.Fetched = len(events)

	jobs := make(chan nasa.Event)
	errs := make(chan error, len(events))

	var wg sync.WaitGroup

	// Start the workers.
	for i := 0; i < s.workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for event := range jobs {
				if err := s.store.UpsertEvent(ctx, event); err != nil {
					errs <- fmt.Errorf("saving event %s: %w", event.ID, err)
				}
			}
		}()
	}

	// Send events to the workers.
sendLoop:
	for _, event := range events {
		select {
		case jobs <- event:
		case <-ctx.Done():
			break sendLoop
		}
	}

	close(jobs)

	// Wait for all workers to finish.
	wg.Wait()
	close(errs)

	// Collect processing results.
	var processingErrors []error

	for err := range errs {
		result.Failed++
		processingErrors = append(processingErrors, err)
	}

	result.Saved = result.Fetched - result.Failed

	if err := errors.Join(processingErrors...); err != nil {
		return result, fmt.Errorf("processing events: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return result, fmt.Errorf("ingestion canceled: %w", err)
	}

	return result, nil
}
