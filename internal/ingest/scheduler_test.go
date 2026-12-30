package ingest

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeRunner struct {
	calls    int
	failures int
}

func (f *fakeRunner) RunOnce(ctx context.Context) (Result, error) {
	f.calls++

	if f.calls <= f.failures {
		return Result{}, errors.New("temporary NASA API failure")
	}

	return Result{
		Fetched: 10,
		Saved:   10,
		Failed:  0,
	}, nil
}

func TestSchedulerRetriesUntilSuccess(t *testing.T) {
	runner := &fakeRunner{
		failures: 2,
	}

	scheduler := NewScheduler(runner, time.Minute)
	scheduler.initialBackoff = time.Millisecond
	scheduler.maxBackoff = time.Millisecond

	scheduler.runCycle(context.Background())

	if runner.calls != 3 {
		t.Fatalf("expected 3 attempts, got %d", runner.calls)
	}
}

func TestSchedulerStopsAfterMaxAttempts(t *testing.T) {
	runner := &fakeRunner{
		failures: 10,
	}

	scheduler := NewScheduler(runner, time.Minute)
	scheduler.maxAttempts = 3
	scheduler.initialBackoff = time.Millisecond
	scheduler.maxBackoff = time.Millisecond

	scheduler.runCycle(context.Background())

	if runner.calls != 3 {
		t.Fatalf("expected 3 attempts, got %d", runner.calls)
	}
}

func TestSchedulerStopsRetryingWhenCanceled(t *testing.T) {
	runner := &fakeRunner{
		failures: 10,
	}

	scheduler := NewScheduler(runner, time.Minute)
	scheduler.initialBackoff = time.Hour

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan struct{})

	go func() {
		defer close(done)
		scheduler.runCycle(ctx)
	}()

	// Wait until the first attempt has happened.
	for runner.calls == 0 {
		time.Sleep(time.Millisecond)
	}

	cancel()

	select {
	case <-done:
		// Scheduler stopped successfully.
	case <-time.After(time.Second):
		t.Fatal("scheduler did not stop after cancellation")
	}

	if runner.calls != 1 {
		t.Fatalf("expected 1 attempt before cancellation, got %d", runner.calls)
	}
}
