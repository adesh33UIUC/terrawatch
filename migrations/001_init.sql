
-- TerraWatch initial database schema

CREATE TABLE events (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT,
    link TEXT NOT NULL,
    closed_at TIMESTAMPTZ,
    raw_json JSONB NOT NULL,
    first_seen_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_seen_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE event_categories (
    event_id TEXT NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    category_id TEXT NOT NULL,
    category_title TEXT NOT NULL,
    PRIMARY KEY (event_id, category_id)
);

CREATE TABLE event_sources (
    event_id TEXT NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    source_id TEXT NOT NULL,
    source_url TEXT NOT NULL,
    PRIMARY KEY (event_id, source_id)
);

CREATE TABLE event_geometries (
    id BIGSERIAL PRIMARY KEY,
    event_id TEXT NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    geometry_date TIMESTAMPTZ NOT NULL,
    geometry_type TEXT NOT NULL,
    coordinates JSONB NOT NULL,
    magnitude_value DOUBLE PRECISION,
    magnitude_unit TEXT
);

-- Indexes for common queries

CREATE INDEX idx_events_closed_at
    ON events(closed_at);

CREATE INDEX idx_events_last_seen
    ON events(last_seen_at DESC);

CREATE INDEX idx_event_categories_category
    ON event_categories(category_id);

CREATE INDEX idx_event_geometries_event_date
    ON event_geometries(event_id, geometry_date DESC);
