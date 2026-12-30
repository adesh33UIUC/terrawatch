/*

Architecture:
NASA Client
    |
    |-- FetchEvents()
            |
            |-- Send HTTP GET request
            |-- Check HTTP response status
            |-- Decode JSON response
            |-- Return []Event or an error

*/

package nasa

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// const eventsURL = "https://eonet.gsfc.nasa.gov/api/v3/events?status=open&limit=100"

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
	resp, err := c.httpClient.Get(c.baseURL + "/events?status=open&limit=100")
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
