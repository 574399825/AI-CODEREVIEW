package handler

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	gitinfra "github.com/ai-codereview/pro/internal/infrastructure/git"
	"github.com/ai-codereview/pro/internal/service"
	"github.com/ai-codereview/pro/pkg/logger"
	"github.com/ai-codereview/pro/pkg/response"
)

type WebhookHandler struct {
	gitRegistry *gitinfra.Registry
	reviewSvc   *service.ReviewService
}

func NewWebhookHandler(gitRegistry *gitinfra.Registry, reviewSvc *service.ReviewService) *WebhookHandler {
	return &WebhookHandler{gitRegistry: gitRegistry, reviewSvc: reviewSvc}
}

// Handle processes incoming webhook requests from Git platforms.
// Route: POST /webhook/:platform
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

	// Build headers map
	headers := make(map[string]string)
	for k, v := range c.Request.Header {
		if len(v) > 0 {
			headers[k] = v[0]
		}
	}

	// Parse event first (to get namespace/repo for looking up webhook secret)
	event, err := adapter.ParseWebhook(payload, headers)
	if err != nil {
		// Unsupported event type is not an error — just 200 and skip
		log.Info("skip webhook event", zap.String("platform", platform), zap.Error(err))
		c.JSON(http.StatusOK, gin.H{"message": "skipped"})
		return
	}

	// Enqueue for async processing
	if err := h.reviewSvc.EnqueueWebhookEvent(event); err != nil {
		log.Warn("enqueue webhook event failed",
			zap.String("platform", platform),
			zap.String("repo", event.RepoName),
			zap.Error(err),
		)
		// Return 200 so Git platform doesn't retry
		c.JSON(http.StatusOK, gin.H{"message": "project not configured"})
		return
	}

	log.Info("webhook event enqueued",
		zap.String("platform", platform),
		zap.String("event", string(event.EventType)),
		zap.String("repo", event.RepoName),
		zap.String("sha", event.CommitSHA),
	)

	c.JSON(http.StatusOK, gin.H{"message": "accepted"})
}
