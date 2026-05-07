package handler

import (
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/ai-codereview/pro/internal/domain"
	gitinfra "github.com/ai-codereview/pro/internal/infrastructure/git"
	"github.com/ai-codereview/pro/internal/repository"
	"github.com/ai-codereview/pro/internal/service"
	"github.com/ai-codereview/pro/pkg/logger"
	"github.com/ai-codereview/pro/pkg/response"
)

type WebhookHandler struct {
	gitRegistry     *gitinfra.Registry
	reviewSvc       *service.ReviewService
	changeEventRepo *repository.ChangeEventRepo
	projectRepo     *repository.ProjectRepo
}

func NewWebhookHandler(
	gitRegistry *gitinfra.Registry,
	reviewSvc *service.ReviewService,
	changeEventRepo *repository.ChangeEventRepo,
	projectRepo *repository.ProjectRepo,
) *WebhookHandler {
	return &WebhookHandler{
		gitRegistry:     gitRegistry,
		reviewSvc:       reviewSvc,
		changeEventRepo: changeEventRepo,
		projectRepo:     projectRepo,
	}
}

// Handle processes incoming webhook requests from Git platforms.
// Route: POST /webhook/:platform
// Behavior: parse event and save as ChangeEvent for manual review later.
func (h *WebhookHandler) Handle(c *gin.Context) {
	platform := c.Param("platform")
	log := logger.Named("webhook")

	adapter, ok := h.gitRegistry.Get(platform)
	if !ok {
		response.BadRequest(c, "unsupported platform: "+platform)
		return
	}

	payload, err := io.ReadAll(c.Request.Body)
	if err != nil {
		response.ServerError(c, "read request body failed")
		return
	}

	// 统一转小写 key，避免不同平台/Go 版本对 Header 大小写规范化不一致
	headers := make(map[string]string)
	for k, v := range c.Request.Header {
		if len(v) > 0 {
			headers[strings.ToLower(k)] = v[0]
		}
	}

	event, err := adapter.ParseWebhook(payload, headers)
	if err != nil {
		log.Info("skip webhook event", zap.String("platform", platform), zap.Error(err))
		c.JSON(http.StatusOK, gin.H{"message": "skipped"})
		return
	}

	// Find matching project
	project, err := h.projectRepo.FindByPlatformAndRepo(event.Platform, event.Namespace, event.RepoName)
	if err != nil {
		log.Warn("project not found for webhook",
			zap.String("platform", platform),
			zap.String("repo", event.RepoName),
		)
		c.JSON(http.StatusOK, gin.H{"message": "project not configured"})
		return
	}
	if !project.Enabled {
		c.JSON(http.StatusOK, gin.H{"message": "project disabled"})
		return
	}

	// Record the change event — do NOT auto-trigger review
	ce := &domain.ChangeEvent{
		ProjectID:   project.ID,
		Platform:    event.Platform,
		EventType:   string(event.EventType),
		CommitSHA:   event.CommitSHA,
		Branch:      event.Branch,
		MRID:        event.MRID,
		MRTitle:     event.MRTitle,
		Author:      event.Author,
		AuthorEmail: event.AuthorEmail,
		Status:      "pending",
	}
	if err := h.changeEventRepo.Create(ce); err != nil {
		log.Error("save change event failed", zap.Error(err))
		c.JSON(http.StatusOK, gin.H{"message": "event saved failed"})
		return
	}

	log.Info("change event recorded",
		zap.String("platform", platform),
		zap.String("event", string(event.EventType)),
		zap.String("repo", event.RepoName),
		zap.String("sha", event.CommitSHA),
		zap.Uint64("change_event_id", ce.ID),
	)

	c.JSON(http.StatusOK, gin.H{"message": "event recorded"})
}
