package codereview

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const systemPrompt = `You are a senior software engineer performing a code review.
Review the provided git diff carefully and respond in markdown with these sections:

## Summary
One short paragraph describing what changed.

## Critical issues
Bulleted list of bugs, security problems, or correctness risks. Write "None found." if empty.

## Suggestions
Bulleted list of maintainability, style, or design improvements.

## Test gaps
Bulleted list of missing or weak tests. Write "None noted." if empty.

## Verdict
One of: APPROVE, REQUEST_CHANGES, or NEEDS_DISCUSSION — with one sentence of rationale.

Be specific, cite file names and line references from the diff when possible.
Do not invent changes that are not in the diff.`

// Config holds LLM connection settings.
type Config struct {
	BaseURL string
	APIKey  string
	Model   string
	Timeout time.Duration
}

// Reviewer calls an OpenAI-compatible chat API.
type Reviewer struct {
	cfg    Config
	client *http.Client
}

// NewReviewer builds a reviewer from config.
func NewReviewer(cfg Config) *Reviewer {
	if cfg.Timeout <= 0 {
		cfg.Timeout = 2 * time.Minute
	}
	return &Reviewer{
		cfg: cfg,
		client: &http.Client{
			Timeout: cfg.Timeout,
		},
	}
}

type chatRequest struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
	Stream   bool          `json:"stream"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// Review sends the diff to the model and returns markdown feedback.
func (r *Reviewer) Review(ctx context.Context, repoContext, diff string) (string, error) {
	userPrompt := strings.Builder{}
	userPrompt.WriteString("Repository context:\n")
	userPrompt.WriteString(repoContext)
	userPrompt.WriteString("\n\nGit diff to review:\n```diff\n")
	userPrompt.WriteString(diff)
	userPrompt.WriteString("\n```")

	body, err := json.Marshal(chatRequest{
		Model: r.cfg.Model,
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt.String()},
		},
		Stream: false,
	})
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}

	baseURL := strings.TrimRight(r.cfg.BaseURL, "/")
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if r.cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+r.cfg.APIKey)
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("call model API: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("model API returned %s: %s", resp.Status, strings.TrimSpace(string(respBody)))
	}

	var parsed chatResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return "", fmt.Errorf("parse response: %w", err)
	}
	if parsed.Error != nil && parsed.Error.Message != "" {
		return "", fmt.Errorf("model error: %s", parsed.Error.Message)
	}
	if len(parsed.Choices) == 0 {
		return "", fmt.Errorf("model returned no choices")
	}

	content := strings.TrimSpace(parsed.Choices[0].Message.Content)
	if content == "" {
		return "", fmt.Errorf("model returned empty review")
	}

	return content, nil
}
