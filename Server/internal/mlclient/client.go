package mlclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/Bhakaresuraj/Service_Watch/Server/internal/models"
)

var ErrUnavailable = errors.New("ML service is unavailable")

type Client struct {
	baseURL    string
	enabled    bool
	httpClient *http.Client
}

func New(baseURL string, enabled bool) *Client {
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		enabled:    enabled,
		httpClient: &http.Client{Timeout: 8 * time.Second},
	}
}

type analyzeRequest struct {
	ServiceID   string            `json:"service_id"`
	ServiceName string            `json:"service_name"`
	Checks      []checkPayloadRow `json:"checks"`
}

type checkPayloadRow struct {
	ID             string    `json:"id"`
	Status         string    `json:"status"`
	HTTPStatusCode *int      `json:"http_status_code"`
	ResponseTimeMs *int64    `json:"response_time_ms"`
	ErrorMessage   *string   `json:"error_message"`
	CheckedAt      time.Time `json:"checked_at"`
}

func (c *Client) Health(ctx context.Context) error {
	if !c.enabled {
		return ErrUnavailable
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/health", nil)
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: status %d", ErrUnavailable, resp.StatusCode)
	}
	return nil
}

func (c *Client) Analyze(
	ctx context.Context,
	svc *models.Service,
	checks []models.HealthCheck,
) (*models.MLInsights, error) {
	if !c.enabled {
		return nil, ErrUnavailable
	}

	rows := make([]checkPayloadRow, len(checks))
	for i, hc := range checks {
		rows[i] = checkPayloadRow{
			ID:             hc.ID,
			Status:         hc.Status,
			HTTPStatusCode: hc.HTTPStatusCode,
			ResponseTimeMs: hc.ResponseTimeMs,
			ErrorMessage:   hc.ErrorMessage,
			CheckedAt:      hc.CheckedAt,
		}
	}

	body, err := json.Marshal(analyzeRequest{
		ServiceID:   svc.ID,
		ServiceName: svc.Name,
		Checks:      rows,
	})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/analyze", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: ml-service returned %d", ErrUnavailable, resp.StatusCode)
	}

	var result models.MLInsights
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("invalid ML response: %w", err)
	}
	return &result, nil
}