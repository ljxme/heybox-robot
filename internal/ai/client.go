package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"heybox-robot/internal/config"
	"heybox-robot/internal/logger"

	"go.uber.org/zap"
)

// Client is an OpenAI-compatible AI client.
type Client struct {
	httpClient *http.Client
	cfg        *config.AIConfig
}

// NewClient creates a new AI client.
func NewClient(cfg *config.AIConfig) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
		cfg: cfg,
	}
}

// Chat sends a chat completion request and returns the response text.
func (c *Client) Chat(messages []any) (string, int, error) {
	if c.cfg.Model == "" {
		return "", 0, fmt.Errorf("AI model not configured")
	}

	reqBody := CompletionRequest{
		Model:    c.cfg.Model,
		Messages: messages,
		Stream:   false,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", 0, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", c.cfg.BaseURL, bytes.NewReader(jsonData))
	if err != nil {
		return "", 0, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.cfg.Token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", 0, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", 0, fmt.Errorf("read response: %w", err)
	}

	var result CompletionResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", 0, fmt.Errorf("parse response: %w (body: %s)", err, string(body))
	}

	if len(result.Choices) == 0 {
		return "", 0, fmt.Errorf("AI returned no choices (body: %s)", string(body))
	}

	totalTokens := result.Usage.TotalToken
	text := result.Choices[0].Msg.Content

	logger.L.Debug("[AI] response received",
		zap.Int("tokens", totalTokens),
		zap.Int("content_len", len(text)),
	)

	return text, totalTokens, nil
}

// ChatSimple sends a simple text-only prompt and returns the response.
func (c *Client) ChatSimple(systemPrompt, userPrompt string) (string, error) {
	sys := ChatMessageString{Role: "system", Content: systemPrompt}
	user := ChatMessageString{Role: "user", Content: userPrompt}
	messages := []any{sys, user}
	text, _, err := c.Chat(messages)
	return text, err
}
