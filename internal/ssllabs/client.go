package ssllabs

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient() *Client {
	return &Client{
		baseURL: "https://api.ssllabs.com/api/v2",
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

type AnalyzeOptions struct {
	StartNew       bool
	All            bool
	FromCache      bool
	IgnoreMismatch bool
	PublishOff     bool
}

func (c *Client) AnalyzeRaw(ctx context.Context, host string, opt AnalyzeOptions) ([]byte, *AnalyzeResponse, error) {
	u, err := url.Parse(c.baseURL + "/analyze")
	if err != nil {
		return nil, nil, fmt.Errorf("parse base url: %w", err)
	}

	q := u.Query()
	q.Set("host", host)

	if opt.PublishOff {
		q.Set("publish", "off")
	}
	// iniciar o reiniciar análisis
	if opt.StartNew {
		q.Set("startNew", "on")
	}
	// Pedir reporte completo
	if opt.All {
		q.Set("all", "on")
	}
	if opt.FromCache {
		q.Set("fromCache", "on")
	}
	if opt.IgnoreMismatch {
		q.Set("ignoreMismatch", "on")
	}

	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, nil, fmt.Errorf("new request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("read body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return body, nil, fmt.Errorf("api http %d: %s", resp.StatusCode, resp.Status)
	}

	var parsed AnalyzeResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return body, nil, fmt.Errorf("json unmarshal: %w", err)
	}

	return body, &parsed, nil
}
