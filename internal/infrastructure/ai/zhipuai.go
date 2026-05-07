package ai

import (
	"context"
	"strings"

	"github.com/ai-codereview/pro/internal/domain"
)

// ZhipuAIReviewer uses the ZhipuAI API (GLM models, OpenAI-compatible endpoint).
type ZhipuAIReviewer struct {
	cfg *domain.AIConfig
}

func NewZhipuAIReviewer(cfg *domain.AIConfig) *ZhipuAIReviewer {
	return &ZhipuAIReviewer{cfg: cfg}
}

func (r *ZhipuAIReviewer) Name() string { return "zhipuai" }

func (r *ZhipuAIReviewer) Review(ctx context.Context, prompt, diff string) (*ReviewResult, error) {
	if r.cfg.APIKey == "" {
		return nil, ErrNoAPIKey
	}

	baseURL := r.cfg.BaseURL
	if baseURL == "" {
		baseURL = "https://open.bigmodel.cn/api/paas"
	}
	endpoint := strings.TrimRight(baseURL, "/") + "/v4/chat/completions"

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
