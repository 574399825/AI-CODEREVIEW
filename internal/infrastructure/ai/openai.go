package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/ai-codereview/pro/internal/domain"
)

// OpenAIReviewer handles OpenAI-compatible APIs (OpenAI, OpenRouter, custom endpoints).
type OpenAIReviewer struct {
	cfg *domain.AIConfig
}

func NewOpenAIReviewer(cfg *domain.AIConfig) *OpenAIReviewer {
	return &OpenAIReviewer{cfg: cfg}
}

func (r *OpenAIReviewer) Name() string { return r.cfg.Provider }

func (r *OpenAIReviewer) Review(ctx context.Context, prompt, diff string) (*ReviewResult, error) {
	if r.cfg.APIKey == "" {
		return nil, ErrNoAPIKey
	}

	baseURL := r.cfg.BaseURL
	if baseURL == "" {
		baseURL = "https://api.openai.com"
	}
	endpoint := strings.TrimRight(baseURL, "/") + "/v1/chat/completions"

	userMsg := fmt.Sprintf("%s\n\n## Code Diff\n\n```diff\n%s\n```", prompt, diff)

	reqBody := map[string]interface{}{
		"model": r.cfg.Model,
		"messages": []map[string]string{
			{"role": "system", "content": "You are an expert code reviewer. Always respond in JSON format."},
			{"role": "user", "content": userMsg},
		},
		"temperature":     r.cfg.Temperature,
		"max_tokens":      r.cfg.MaxTokens,
		"response_format": map[string]string{"type": "json_object"},
	}

	return doOpenAIRequest(ctx, endpoint, r.cfg.APIKey, reqBody)
}

func doOpenAIRequest(ctx context.Context, endpoint, apiKey string, reqBody map[string]interface{}) (*ReviewResult, error) {
	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("AI API error %d: %s", resp.StatusCode, string(respBody))
	}

	var apiResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			TotalTokens int `json:"total_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("parse AI response: %w", err)
	}
	if len(apiResp.Choices) == 0 {
		return nil, fmt.Errorf("empty AI response")
	}

	content := apiResp.Choices[0].Message.Content
	result, err := parseReviewJSON(content)
	if err != nil {
		// If JSON parsing fails, return a basic result with the raw output
		return &ReviewResult{
			Score:      50,
			Summary:    content,
			TokensUsed: apiResp.Usage.TotalTokens,
			RawOutput:  content,
		}, nil
	}
	result.TokensUsed = apiResp.Usage.TotalTokens
	result.RawOutput = content
	return result, nil
}

// parseReviewJSON parses the standard JSON review response.
func parseReviewJSON(content string) (*ReviewResult, error) {
	// Strip markdown code fences if present
	content = strings.TrimSpace(content)
	if strings.HasPrefix(content, "```") {
		lines := strings.Split(content, "\n")
		if len(lines) > 2 {
			content = strings.Join(lines[1:len(lines)-1], "\n")
		}
	}

	var raw struct {
		Score   int     `json:"score"`
		Summary string  `json:"summary"`
		Issues  []Issue `json:"issues"`
	}
	if err := json.Unmarshal([]byte(content), &raw); err != nil {
		return nil, err
	}
	return &ReviewResult{
		Score:   raw.Score,
		Summary: raw.Summary,
		Issues:  raw.Issues,
	}, nil
}
