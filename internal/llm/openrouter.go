package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	endpoint   string
	model      string
	httpClient *http.Client
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Model     string    `json:"model"`
	Messages  []Message `json:"messages"`
	MaxTokens int       `json:"max_tokens,omitempty"`
	Reasoning Reasoning `json:"reasoning"`
}

type Choice struct {
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason"`
}

type ChatResponse struct {
	ID      string   `json:"id"`
	Model   string   `json:"model"`
	Choices []Choice `json:"choices"`
}

type Reasoning struct {
	Enabled bool `json:"enabled"`
}

func NewClient(endpoint, model string) *Client {
	return &Client{
		endpoint: endpoint,
		model:    model,
		httpClient: &http.Client{
			Timeout: 110 * time.Second,
		},
	}
}

func (c *Client) Chat(
	ctx context.Context,
	messages []Message,
	maxTokens int,
) (string, error) {

	payload := ChatRequest{
		Model:     c.model,
		Messages:  messages,
		MaxTokens: maxTokens,
		Reasoning: Reasoning{
			Enabled: false,
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.endpoint,
		bytes.NewReader(body),
	)
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("LLM request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf(
			"openrouter returned status %d",
			resp.StatusCode,
		)
	}

	var result ChatResponse

	// Decode the response before accessing its fields.
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}

	if len(result.Choices) == 0 {
		return "", fmt.Errorf("no response from LLM")
	}

	choice := result.Choices[0]

	log.Printf(
		"[OPENROUTER] Model: %s, Finish reason: %s",
		result.Model,
		choice.FinishReason,
	)

	if choice.FinishReason == "length" {
		return "", fmt.Errorf(
			"LLM exceeded output token limit: model=%s",
			result.Model,
		)
	}

	if strings.TrimSpace(choice.Message.Content) == "" {
		return "", fmt.Errorf(
			"LLM returned empty content: model=%s, finish_reason=%s",
			result.Model,
			choice.FinishReason,
		)
	}

	return choice.Message.Content, nil
}
