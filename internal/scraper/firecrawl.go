package scrapper

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Client struct {
	endpoint   string
	httpClient *http.Client
}

type ScrapeRequest struct {
	URL     string   `json:"url"`
	Formats []string `json:"formats"`
}

type Article struct {
	Markdown string `json:"markdown"`
}

type ScrapeResponse struct {
	Success bool    `json:"success"`
	Data    Article `json:"data"`
}

func NewClient(endpoint string) *Client {
	return &Client{
		endpoint: endpoint,
		httpClient: &http.Client{
			Timeout: 90 * time.Second,
		},
	}
}

func (c *Client) Scrape(ctx context.Context, url string) (*Article, error) {

	payload := ScrapeRequest{
		URL:     url,
		Formats: []string{"markdown"},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.endpoint,
		bytes.NewReader(body),
	)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("scrape request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"firecrawl returned status %d",
			resp.StatusCode,
		)
	}

	var result ScrapeResponse

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	if !result.Success {
		return nil, fmt.Errorf("article extraction failed")
	}

	if result.Data.Markdown == "" {
		return nil, fmt.Errorf("article content is empty")
	}

	return &result.Data, nil

}
