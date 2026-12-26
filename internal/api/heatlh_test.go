package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthHandler(t *testing.T) {
	// Create a simulated HTTP request.
	req := httptest.NewRequest(http.MethodGet, "/health", nil)

	// Create a response recorder.
	rec := httptest.NewRecorder()

	// Execute the handler.
	HealthHandler(rec, req)

	// Check the HTTP status code.
	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d",
			http.StatusOK, rec.Code)
	}

	// Decode the JSON response.
	var response HealthResponse

	err := json.NewDecoder(rec.Body).Decode(&response)
	if err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	// Verify the response fields.
	if response.Status != "ok" {
		t.Errorf("expected status 'ok', got %q", response.Status)
	}

	if response.Service != "terrawatch" {
		t.Errorf("expected service 'terrawatch', got %q", response.Service)
	}
}
