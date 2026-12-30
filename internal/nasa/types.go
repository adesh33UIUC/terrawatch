package nasa

import (
	"encoding/json"
	"time"
)

type EventsResponse struct {
	Events []Event `json:"events"`
}

type Event struct {
	ID          string          `json:"id"`
	Title       string          `json:"title"`
	Description *string         `json:"description"`
	Link        string          `json:"link"`
	Closed      *time.Time      `json:"closed"`
	Categories  []Category      `json:"categories"`
	Sources     []Source        `json:"sources"`
	Geometry    []Geometry      `json:"geometry"`
	RawJSON     json.RawMessage `json:"-"`
}

type Category struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type Source struct {
	ID  string `json:"id"`
	URL string `json:"url"`
}

type Geometry struct {
	Date           time.Time       `json:"date"`
	Type           string          `json:"type"`
	Coordinates    json.RawMessage `json:"coordinates"`
	MagnitudeValue *float64        `json:"magnitudeValue"`
	MagnitudeUnit  *string         `json:"magnitudeUnit"`
}

func (e *Event) UnmarshalJSON(data []byte) error {
	type eventAlias Event

	var decoded eventAlias
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	*e = Event(decoded)
	e.RawJSON = append(json.RawMessage(nil), data...)

	return nil
}
