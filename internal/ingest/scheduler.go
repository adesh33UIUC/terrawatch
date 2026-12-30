package ingest

import (
	"context"
	//"errors"
	"log"
	"math/rand"
	"time"
)

const (
	DefaultPollInterval = 5 * time.Minute
	DefaultMaxAttempts  = 5
	DefaultInitialDelay = 1 * time.Second
	DefaultMaxDelay     = 30 * time.Second
)

type Runner interface {
	RunOnce(ctx context.Context) (Result, error)
}

type Scheduler struct {
	runner         Runner
	interval       time.Duration
	maxAttempts    int
	initialBackoff time.Duration
	maxBackoff     time.Duration
}

func NewScheduler(runner Runner, interval time.Duration) *Scheduler {
	if interval <= 0 {
		interval = DefaultPollInterval
	}

	return &Scheduler{
		runner:         runner,
		interval:       interval,
		maxAttempts:    DefaultMaxAttempts,
		initialBackoff: DefaultInitialDelay,
		maxBackoff:     DefaultMaxDelay,
	}
}

// Run executes ingestion immediately and then on every scheduled interval.
func (s *Scheduler) Run(ctx context.Context) error {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	// Run immediately on startup.
	s.runCycle(ctx)

	for {
		select {
		case <-ctx.Done():
			log.Println("Ingestion scheduler shutting down")
			return ctx.Err()

		case <-ticker.C:
			s.runCycle(ctx)
		}
	}
}

// runCycle retries failed ingestion cycles using exponential backoff.
func (s *Scheduler) runCycle(ctx context.Context) {
	for attempt := 1; attempt <= s.maxAttempts; attempt++ {
		if ctx.Err() != nil {
			return
		}

		log.Printf("Starting ingestion attempt %d/%d", attempt, s.maxAttempts)

		result, err := s.runner.RunOnce(ctx)

		if err == nil {
			log.Printf(
				"Ingestion cycle completed: fetched=%d saved=%d failed=%d",
				result.Fetched,
				result.Saved,
				result.Failed,
			)
			return
		}

		if ctx.Err() != nil {
			log.Println("Ingestion canceled during shutdown")
			return
		}

		if attempt == s.maxAttempts {
			log.Printf(
				"Ingestion failed after %d attempts: %v",
				s.maxAttempts,
				err,
			)
			return
		}

		delay := s.retryDelay(attempt)

		log.Printf(
			"Ingestion attempt %d failed: %v. Retrying in %s",
			attempt,
			err,
			delay,
		)

		timer := time.NewTimer(delay)

		select {
		case <-ctx.Done():
			if !timer.Stop() {
				<-timer.C
			}
			log.Println("Retry canceled during shutdown")
			return

		case <-timer.C:
			// Continue to the next attempt.
		}
	}
}

// retryDelay calculates exponential backoff with random jitter.
func (s *Scheduler) retryDelay(retryNumber int) time.Duration {
	delay := s.initialBackoff

	for i := 1; i < retryNumber; i++ {
		if delay >= s.maxBackoff/2 {
			delay = s.maxBackoff
			break
		}
		delay *= 2
	}

	// Add jitter between 50% and 150% of the calculated delay.
	jitter := 0.5 + rand.Float64()
	delay = time.Duration(float64(delay) * jitter)

	if delay > s.maxBackoff {
		delay = s.maxBackoff
	}

	if delay < time.Millisecond {
		delay = time.Millisecond
	}

	return delay
}

// Keep errors imported for use in error classification if needed
// by future scheduler extensions.
//var _ = errors.Is
