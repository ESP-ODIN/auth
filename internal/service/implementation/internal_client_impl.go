package implementation

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type HTTPInternalClient struct {
	marketplaceURL string
	socialURL      string
	serviceKey     string
	httpClient     *http.Client
}

func NewHTTPInternalClient(marketplaceURL, socialURL, serviceKey string) *HTTPInternalClient {
	return &HTTPInternalClient{
		marketplaceURL: marketplaceURL,
		socialURL:      socialURL,
		serviceKey:     serviceKey,
		httpClient:     &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *HTTPInternalClient) NotifyMarketplaceAccountDeleted(ctx context.Context, userID string, deleteAgents bool) error {
	url := fmt.Sprintf("%s/internal/creators/%s/account-deleted", c.marketplaceURL, userID)

	body, err := json.Marshal(map[string]bool{"delete_agents": deleteAgents})
	if err != nil {
		return fmt.Errorf("marshal marketplace request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create marketplace request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Service-Key", c.serviceKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("marketplace unreachable: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("marketplace returned %d", resp.StatusCode)
	}
	return nil
}

func (c *HTTPInternalClient) NotifySocialAccountDeleted(ctx context.Context, userID string) error {
	url := fmt.Sprintf("%s/internal/users/%s", c.socialURL, userID)

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, url, nil)
	if err != nil {
		return fmt.Errorf("create social request: %w", err)
	}
	req.Header.Set("X-Service-Key", c.serviceKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("social unreachable: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("social returned %d", resp.StatusCode)
	}
	return nil
}
