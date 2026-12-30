package nasa

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchEvents(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/events" {
				t.Errorf("expected path /events, got %s", r.URL.Path)
			}

			if r.URL.Query().Get("status") != "open" {
				t.Errorf("expected status=open")
			}

			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintln(w, `{
                "events": [
                    {
                        "id": "EONET_123",
                        "title": "Test Wildfire",
                        "closed": null,
                        "categories": [],
                        "sources": [],
                        "geometry": []
                    }
                ]
            }`)
		},
	))
	defer server.Close()

	client := NewClient()
	client.baseURL = server.URL

	events, err := client.FetchEvents()
	if err != nil {
		t.Fatalf("FetchEvents returned an error: %v", err)
	}

	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}

	if events[0].ID != "EONET_123" {
		t.Errorf("expected event ID EONET_123, got %s", events[0].ID)
	}

	if events[0].Title != "Test Wildfire" {
		t.Errorf("expected title Test Wildfire, got %s", events[0].Title)
	}
}

// Nasa returns an HTTP 500
func TestFetchEventsHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "NASA unavailable", http.StatusInternalServerError)
		},
	))
	defer server.Close()

	client := NewClient()
	client.baseURL = server.URL

	_, err := client.FetchEvents()

	if err == nil {
		t.Fatal("expected an error for HTTP 500 response")
	}
}

// Nasa returns invalid JSON
func TestFetchEventsInvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintln(w, `{"events": [invalid json]}`)
		},
	))
	defer server.Close()

	client := NewClient()
	client.baseURL = server.URL

	_, err := client.FetchEvents()

	if err == nil {
		t.Fatal("expected an error for invalid JSON")
	}
}
