package store

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/adesh33UIUC/terrawatch/internal/nasa"
)

func newMockStore(t *testing.T) (*Store, sqlmock.Sqlmock) {
	t.Helper()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("creating SQL mock: %v", err)
	}

	t.Cleanup(func() {
		db.Close()
	})

	return New(db), mock
}

func TestUpsertEvent(t *testing.T) {
	store, mock := newMockStore(t)

	event := nasa.Event{
		ID:    "EONET_12345",
		Title: "Test wildfire",
		Link:  "https://example.com/event",
		Geometry: []nasa.Geometry{
			{
				Date:        time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC),
				Type:        "Point",
				Coordinates: []byte("[-120.5, 38.2]"),
			},
		},
	}

	mock.ExpectBegin()

	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO events")).
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectExec(regexp.QuoteMeta("DELETE FROM event_categories")).
		WithArgs(event.ID).
		WillReturnResult(sqlmock.NewResult(0, 0))

	mock.ExpectExec(regexp.QuoteMeta("DELETE FROM event_sources")).
		WithArgs(event.ID).
		WillReturnResult(sqlmock.NewResult(0, 0))

	mock.ExpectExec(regexp.QuoteMeta("DELETE FROM event_geometries")).
		WithArgs(event.ID).
		WillReturnResult(sqlmock.NewResult(0, 0))

	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO event_geometries")).
		WithArgs(
			event.ID,
			event.Geometry[0].Date,
			event.Geometry[0].Type,
			string(event.Geometry[0].Coordinates),
			event.Geometry[0].MagnitudeValue,
			event.Geometry[0].MagnitudeUnit,
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectCommit()

	if err := store.UpsertEvent(context.Background(), event); err != nil {
		t.Fatalf("UpsertEvent returned an error: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}

func TestUpsertEventRollsBackOnFailure(t *testing.T) {
	store, mock := newMockStore(t)

	event := nasa.Event{
		ID:    "EONET_12345",
		Title: "Test wildfire",
		Link:  "https://example.com/event",
	}

	mock.ExpectBegin()

	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO events")).
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectExec(regexp.QuoteMeta("DELETE FROM event_categories")).
		WithArgs(event.ID).
		WillReturnResult(sqlmock.NewResult(0, 0))

	mock.ExpectExec(regexp.QuoteMeta("DELETE FROM event_sources")).
		WithArgs(event.ID).
		WillReturnResult(sqlmock.NewResult(0, 0))

	mock.ExpectExec(regexp.QuoteMeta("DELETE FROM event_geometries")).
		WithArgs(event.ID).
		WillReturnResult(sqlmock.NewResult(0, 0))

	// Simulate a database failure when saving categories.
	event.Categories = []nasa.Category{
		{ID: "wildfires", Title: "Wildfires"},
	}

	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO event_categories")).
		WillReturnError(errors.New("simulated database failure"))

	mock.ExpectRollback()

	err := store.UpsertEvent(context.Background(), event)
	if err == nil {
		t.Fatal("expected UpsertEvent to return an error")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}

var _ *sql.DB
