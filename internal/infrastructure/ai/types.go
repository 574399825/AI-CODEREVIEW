package ai

import (
	"context"
	"errors"

	"github.com/ai-codereview/pro/internal/domain"
)

var ErrNoAPIKey = errors.New("AI provider API key is not configured")

// ReviewResult AI 审查结果
type ReviewResult struct {
	Score      int       `json:"score"`
	Summary    string    `json:"summary"`
	Issues     []Issue   `json:"issues"`
	TokensUsed int       `json:"tokens_used"`
	RawOutput  string    `json:"raw_output"`
}

// Issue 代码问题
type Issue struct {
	Severity    string `json:"severity"`    // critical | major | minor | info
	Category    string `json:"category"`    // security | performance | style | logic | ...
	File        string `json:"file"`
	Line        int    `json:"line"`
	Description string `json:"description"`
	Suggestion  string `json:"suggestion"`
}

// Reviewer AI 审查适配器接口
type Reviewer interface {
	// Name 返回 provider 名称
	Name() string

	// Review 对 diff 进行代码审查
	Review(ctx context.Context, prompt, diff string) (*ReviewResult, error)
}

// Factory 根据 AIConfig 创建对应 Reviewer
func Factory(cfg *domain.AIConfig) (Reviewer, error) {
	switch cfg.Provider {
	case "openai", "openrouter":
		return NewOpenAIReviewer(cfg), nil
	case "deepseek":
		return NewDeepSeekReviewer(cfg), nil
	case "zhipuai":
		return NewZhipuAIReviewer(cfg), nil
	case "ollama":
		return NewOllamaReviewer(cfg), nil
	case "vllm":
		return NewVLLMReviewer(cfg), nil
	case "bailian":
		return NewBailianReviewer(cfg), nil
	default:
		// fall back to openai-compatible
		return NewOpenAIReviewer(cfg), nil
	}
}
