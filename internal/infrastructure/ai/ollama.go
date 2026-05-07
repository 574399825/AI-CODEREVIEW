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

// OllamaReviewer uses the Ollama local API.
type OllamaReviewer struct {
	cfg *domain.AIConfig
}

func NewOllamaReviewer(cfg *domain.AIConfig) *OllamaReviewer {
	return &OllamaReviewer{cfg: cfg}
}

func (r *OllamaReviewer) Name() string { return "ollama" }

func (r *OllamaReviewer) Review(ctx context.Context, prompt, diff string) (*ReviewResult, error) {
	baseURL := r.cfg.BaseURL
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}
	endpoint := strings.TrimRight(baseURL, "/") + "/api/chat"

	reqBody := map[string]interface{}{
		"model": r.cfg.Model,
		"messages": []map[string]string{
			{"role": "system", "content": "You are an expert code reviewer. Always respond in JSON format."},
			{"role": "user", "content": buildUserMessage(prompt, diff)},
		},
		"stream": false,
		"options": map[string]interface{}{
			"temperature": r.cfg.Temperature,
			"num_predict": r.cfg.MaxTokens,
		},
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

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
		return nil, fmt.Errorf("ollama API error %d: %s", resp.StatusCode, string(respBody))
	}

	var apiResp struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
		EvalCount int `json:"eval_count"`
	}
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("parse ollama response: %w", err)
	}

	content := apiResp.Message.Content
	result, err := parseReviewJSON(content)
	if err != nil {
		return &ReviewResult{
			Score:      50,
			Summary:    content,
			TokensUsed: apiResp.EvalCount,
			RawOutput:  content,
		}, nil
	}
	result.TokensUsed = apiResp.EvalCount
	result.RawOutput = content
	return result, nil
}

// VLLMReviewer uses the vLLM OpenAI-compatible API.
type VLLMReviewer struct {
	cfg *domain.AIConfig
}

func NewVLLMReviewer(cfg *domain.AIConfig) *VLLMReviewer {
	return &VLLMReviewer{cfg: cfg}
}

func (r *VLLMReviewer) Name() string { return "vllm" }

func (r *VLLMReviewer) Review(ctx context.Context, prompt, diff string) (*ReviewResult, error) {
	baseURL := r.cfg.BaseURL
	if baseURL == "" {
		baseURL = "http://localhost:8000"
	}
	endpoint := strings.TrimRight(baseURL, "/") + "/v1/chat/completions"

	reqBody := map[string]interface{}{
		"model": r.cfg.Model,
		"messages": []map[string]string{
			{"role": "system", "content": "You are an expert code reviewer. Always respond in JSON format."},
			{"role": "user", "content": buildUserMessage(prompt, diff)},
		},
		"temperature": r.cfg.Temperature,
		"max_tokens":  r.cfg.MaxTokens,
	}

	apiKey := r.cfg.APIKey
	if apiKey == "" {
		apiKey = "EMPTY"
	}
	return doOpenAIRequest(ctx, endpoint, apiKey, reqBody)
}
