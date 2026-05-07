package ai

import (
	"context"
	"strings"

	"github.com/ai-codereview/pro/internal/domain"
)

// BailianReviewer uses Alibaba Cloud Bailian (DashScope) API.
// The API is OpenAI-compatible via the /compatible-mode endpoint.
type BailianReviewer struct {
	cfg *domain.AIConfig
}

func NewBailianReviewer(cfg *domain.AIConfig) *BailianReviewer {
	return &BailianReviewer{cfg: cfg}
}

func (r *BailianReviewer) Name() string { return "bailian" }

func (r *BailianReviewer) Review(ctx context.Context, prompt, diff string) (*ReviewResult, error) {
	if r.cfg.APIKey == "" {
		return nil, ErrNoAPIKey
	}

	baseURL := r.cfg.BaseURL
	if baseURL == "" {
		baseURL = "https://dashscope.aliyuncs.com/compatible-mode"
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

	return doOpenAIRequest(ctx, endpoint, r.cfg.APIKey, reqBody)
}
