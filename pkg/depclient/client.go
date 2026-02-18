package depclient

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client calls the dependency simulator service.
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

// NewClient creates a dep client pointing at the given base URL.
// FIXED: Added transport-level timeouts to prevent hanging requests.
func NewClient(baseURL string) *Client {
	return &Client{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 2 * time.Second, // Overall request timeout
			Transport: &http.Transport{
				TLSHandshakeTimeout:   1 * time.Second,
				ResponseHeaderTimeout: 1 * time.Second,
				IdleConnTimeout:       30 * time.Second,
			},
		},
	}
}

// Call invokes the /work endpoint on the dep service.
// FIXED: Now uses context for deadline propagation and cancellation.
func Call(ctx context.Context, c *Client, sleep string, failRate string) (string, error) {
	// Enforce a request-level deadline using context
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	url := fmt.Sprintf("%s/work?sleep=%s&fail=%s", c.BaseURL, sleep, failRate)

	// Use NewRequestWithContext so the HTTP call respects cancellation
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("creating request: %w", err)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("dep call failed: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("reading dep response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("dep returned %d: %s", resp.StatusCode, string(body))
	}
	return string(body), nil
}
