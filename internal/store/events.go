package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/adesh33UIUC/terrawatch/internal/nasa"
)

type Store struct {
	db *sql.DB
}

func New(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) UpsertEvent(ctx context.Context, event nasa.Event) error {
	rawJSON := event.RawJSON

	if len(rawJSON) == 0 {
		var err error
		rawJSON, err = json.Marshal(event)
		if err != nil {
			return fmt.Errorf("marshaling event %s: %w", event.ID, err)
		}
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("starting event transaction: %w", err)
	}
	defer tx.Rollback()

	// Insert the event or update it if it already exists.
	_, err = tx.ExecContext(ctx, `
        INSERT INTO events (
            id, title, description, link, closed_at,
            raw_json, first_seen_at, last_seen_at
        )
        VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
        ON CONFLICT (id) DO UPDATE SET
            title = EXCLUDED.title,
            description = EXCLUDED.description,
            link = EXCLUDED.link,
            closed_at = EXCLUDED.closed_at,
            raw_json = EXCLUDED.raw_json,
            last_seen_at = NOW()
    `,
		event.ID,
		event.Title,
		event.Description,
		event.Link,
		event.Closed,
		string(rawJSON),
	)
	if err != nil {
		return fmt.Errorf("saving event %s: %w", event.ID, err)
	}

	// Replace related records with the latest NASA data.
	for _, table := range []string{
		"event_categories",
		"event_sources",
		"event_geometries",
	} {
		query := "DELETE FROM " + table + " WHERE event_id = $1"

		if _, err := tx.ExecContext(ctx, query, event.ID); err != nil {
			return fmt.Errorf("clearing %s for event %s: %w", table, event.ID, err)
		}
	}

	// Save categories.
	for _, category := range event.Categories {
		_, err := tx.ExecContext(ctx, `
            INSERT INTO event_categories (
                event_id, category_id, category_title
            )
            VALUES ($1, $2, $3)
        `, event.ID, category.ID, category.Title)

		if err != nil {
			return fmt.Errorf("saving category for event %s: %w", event.ID, err)
		}
	}

	// Save sources.
	for _, source := range event.Sources {
		_, err := tx.ExecContext(ctx, `
            INSERT INTO event_sources (
                event_id, source_id, source_url
            )
            VALUES ($1, $2, $3)
        `, event.ID, source.ID, source.URL)

		if err != nil {
			return fmt.Errorf("saving source for event %s: %w", event.ID, err)
		}
	}

	// Save geographic observations.
	for _, geometry := range event.Geometry {
		if len(geometry.Coordinates) == 0 ||
			!json.Valid(geometry.Coordinates) {
			return fmt.Errorf("invalid coordinates for event %s", event.ID)
		}

		_, err := tx.ExecContext(ctx, `
            INSERT INTO event_geometries (
                event_id, geometry_date, geometry_type,
                coordinates, magnitude_value, magnitude_unit
            )
            VALUES ($1, $2, $3, $4, $5, $6)
        `,
			event.ID,
			geometry.Date,
			geometry.Type,
			string(geometry.Coordinates),
			geometry.MagnitudeValue,
			geometry.MagnitudeUnit,
		)

		if err != nil {
			return fmt.Errorf("saving geometry for event %s: %w", event.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing event %s: %w", event.ID, err)
	}

	return nil
}

func (s *Store) ListEvents(ctx context.Context) ([]nasa.Event, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT raw_json
		FROM events
		ORDER BY last_seen_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("querying events: %w", err)
	}
	defer rows.Close()

	events := make([]nasa.Event, 0)

	for rows.Next() {
		var rawJSON []byte

		if err := rows.Scan(&rawJSON); err != nil {
			return nil, fmt.Errorf("scanning event: %w", err)
		}

		var event nasa.Event
		if err := json.Unmarshal(rawJSON, &event); err != nil {
			return nil, fmt.Errorf("decoding stored event: %w", err)
		}

		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating through events: %w", err)
	}

	return events, nil
}
