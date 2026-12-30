package nasa

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Client struct {
	httpClient *http.Client
	baseURL    string
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
		baseURL: "https://eonet.gsfc.nasa.gov/api/v3",
	}
}

func (c *Client) FetchEvents() ([]Event, error) {
	return c.FetchEventsContext(context.Background())
}

func (c *Client) FetchEventsContext(ctx context.Context) ([]Event, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		c.baseURL+"/events?status=open&limit=100",
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("creating NASA request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching NASA events: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("NASA API returned status: %s", resp.Status)
	}

	var result EventsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decoding NASA response: %w", err)
	}

	return result.Events, nil
}
