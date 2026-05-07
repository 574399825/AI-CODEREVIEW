package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/ai-codereview/pro/internal/domain"
	"github.com/ai-codereview/pro/internal/repository"
	"github.com/ai-codereview/pro/pkg/response"
)

// AIConfigHandler

type AIConfigHandler struct {
	repo *repository.AIConfigRepo
}

func NewAIConfigHandler(repo *repository.AIConfigRepo) *AIConfigHandler {
	return &AIConfigHandler{repo: repo}
}

func (h *AIConfigHandler) List(c *gin.Context) {
	configs, err := h.repo.List()
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, configs)
}

func (h *AIConfigHandler) Create(c *gin.Context) {
	var req aiConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	cfg := &domain.AIConfig{
		Name:        req.Name,
		Provider:    req.Provider,
		Model:       req.Model,
		APIKey:      req.APIKey,
		BaseURL:     req.BaseURL,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
		IsDefault:   req.IsDefault,
	}
	if err := h.repo.Create(cfg); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, cfg)
}

func (h *AIConfigHandler) Update(c *gin.Context) {
	id := parseID(c)
	var req aiConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	cfg, err := h.repo.FindByID(id)
	if err != nil {
		response.NotFound(c, "AI config not found")
		return
	}
	cfg.Name = req.Name
	cfg.Provider = req.Provider
	cfg.Model = req.Model
	if req.APIKey != "" {
		cfg.APIKey = req.APIKey
	}
	cfg.BaseURL = req.BaseURL
	cfg.Temperature = req.Temperature
	cfg.MaxTokens = req.MaxTokens
	if err := h.repo.Update(cfg); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, cfg)
}

func (h *AIConfigHandler) Delete(c *gin.Context) {
	id := parseID(c)
	if err := h.repo.Delete(id); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, nil)
}

func (h *AIConfigHandler) SetDefault(c *gin.Context) {
	id := parseID(c)
	if err := h.repo.SetDefault(id); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, nil)
}

type aiConfigRequest struct {
	Name        string  `json:"name" binding:"required"`
	Provider    string  `json:"provider" binding:"required"`
	Model       string  `json:"model" binding:"required"`
	APIKey      string  `json:"api_key"`
	BaseURL     string  `json:"base_url"`
	Temperature float64 `json:"temperature"`
	MaxTokens   int     `json:"max_tokens"`
	IsDefault   bool    `json:"is_default"`
}

// IMConfigHandler

type IMConfigHandler struct {
	repo *repository.IMConfigRepo
}

func NewIMConfigHandler(repo *repository.IMConfigRepo) *IMConfigHandler {
	return &IMConfigHandler{repo: repo}
}

func (h *IMConfigHandler) ListByProject(c *gin.Context) {
	projectID := parseID(c)
	configs, err := h.repo.ListByProjectID(projectID)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, configs)
}

func (h *IMConfigHandler) Create(c *gin.Context) {
	var req imConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	cfg := &domain.IMConfig{
		ProjectID:      req.ProjectID,
		Type:           req.Type,
		WebhookURL:     req.WebhookURL,
		Secret:         req.Secret,
		ScoreThreshold: req.ScoreThreshold,
		AtSubmitter:    req.AtSubmitter,
		Enabled:        true,
	}
	if err := h.repo.Create(cfg); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, cfg)
}

func (h *IMConfigHandler) Update(c *gin.Context) {
	id := parseID(c)
	var req imConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	cfg, err := h.repo.FindByID(id)
	if err != nil {
		response.NotFound(c, "IM config not found")
		return
	}
	cfg.Type = req.Type
	cfg.WebhookURL = req.WebhookURL
	if req.Secret != "" {
		cfg.Secret = req.Secret
	}
	cfg.ScoreThreshold = req.ScoreThreshold
	cfg.AtSubmitter = req.AtSubmitter
	if req.Enabled != nil {
		cfg.Enabled = *req.Enabled
	}
	if err := h.repo.Update(cfg); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, cfg)
}

func (h *IMConfigHandler) Delete(c *gin.Context) {
	id := parseID(c)
	if err := h.repo.Delete(id); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, nil)
}

type imConfigRequest struct {
	ProjectID      uint64 `json:"project_id" binding:"required"`
	Type           string `json:"type" binding:"required,oneof=dingtalk wecom feishu"`
	WebhookURL     string `json:"webhook_url" binding:"required"`
	Secret         string `json:"secret"`
	ScoreThreshold int    `json:"score_threshold"`
	AtSubmitter    bool   `json:"at_submitter"`
	Enabled        *bool  `json:"enabled"`
}
