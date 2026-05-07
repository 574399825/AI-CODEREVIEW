package ai

import (
	"context"
	"strings"

	"github.com/ai-codereview/pro/internal/domain"
)

// DeepSeekReviewer uses the DeepSeek API (OpenAI-compatible).
type DeepSeekReviewer struct {
	cfg *domain.AIConfig
}

func NewDeepSeekReviewer(cfg *domain.AIConfig) *DeepSeekReviewer {
	return &DeepSeekReviewer{cfg: cfg}
}

func (r *DeepSeekReviewer) Name() string { return "deepseek" }

func (r *DeepSeekReviewer) Review(ctx context.Context, prompt, diff string) (*ReviewResult, error) {
	if r.cfg.APIKey == "" {
		return nil, ErrNoAPIKey
	}

	baseURL := r.cfg.BaseURL
	if baseURL == "" {
		baseURL = "https://api.deepseek.com"
	}
	endpoint := strings.TrimRight(baseURL, "/") + "/v1/chat/completions"

	userMsg := buildUserMessage(prompt, diff)

	reqBody := map[string]interface{}{
		"model": r.cfg.Model,
		"messages": []map[string]string{
			{"role": "system", "content": "You are an expert code reviewer. Always respond in JSON format."},
			{"role": "user", "content": userMsg},
		},
		"temperature": r.cfg.Temperature,
		"max_tokens":  r.cfg.MaxTokens,
	}

	return doOpenAIRequest(ctx, endpoint, r.cfg.APIKey, reqBody)
}

func buildUserMessage(prompt, diff string) string {
	return prompt + "\n\n## Code Diff\n\n```diff\n" + diff + "\n```"
}
