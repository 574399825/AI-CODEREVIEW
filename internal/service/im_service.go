package service

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"github.com/ai-codereview/pro/internal/domain"
	"github.com/ai-codereview/pro/internal/infrastructure/im"
	"github.com/ai-codereview/pro/internal/repository"
	"github.com/ai-codereview/pro/pkg/logger"
)

type IMService struct {
	imConfigRepo *repository.IMConfigRepo
	notifiers    map[string]im.Notifier
}

func NewIMService(imConfigRepo *repository.IMConfigRepo) *IMService {
	return &IMService{
		imConfigRepo: imConfigRepo,
		notifiers: map[string]im.Notifier{
			"dingtalk": im.NewDingTalkNotifier(),
			"wecom":    im.NewWeComNotifier(),
			"feishu":   im.NewFeishuNotifier(),
		},
	}
}

// NotifyIfNeeded sends IM notification if score falls below threshold
func (s *IMService) NotifyIfNeeded(ctx context.Context, project *domain.Project, record *domain.ReviewRecord) {
	configs, err := s.imConfigRepo.ListByProjectID(project.ID)
	if err != nil || len(configs) == 0 {
		return
	}

	log := logger.Named("im")

	for _, cfg := range configs {
		if !cfg.Enabled {
			continue
		}
		if record.Score >= cfg.ScoreThreshold {
			continue
		}

		notifier, ok := s.notifiers[cfg.Type]
		if !ok {
			log.Warn("unknown IM type", zap.String("type", cfg.Type))
			continue
		}

		msg := im.NotifyMessage{
			Title:     fmt.Sprintf("⚠️ Code Review Alert: %s", project.Name),
			Content:   fmt.Sprintf("The review score **%d** is below threshold **%d**.\n\n%s", record.Score, cfg.ScoreThreshold, record.Summary),
			Score:     record.Score,
			Author:    record.Author,
			RepoURL:   project.CloneURL,
			CommitSHA: record.CommitSHA,
		}

		if cfg.AtSubmitter && record.AuthorEmail != "" {
			// For DingTalk, we'd need phone mapping; use email as fallback identifier
			msg.AtMobiles = []string{record.AuthorEmail}
			msg.AtUserIDs = []string{record.AuthorEmail}
		}

		if err := notifier.Send(ctx, cfg.WebhookURL, cfg.Secret, msg); err != nil {
			log.Error("send IM notification failed",
				zap.String("type", cfg.Type),
				zap.Uint64("project_id", project.ID),
				zap.Error(err),
			)
		} else {
			log.Info("IM notification sent",
				zap.String("type", cfg.Type),
				zap.Uint64("project_id", project.ID),
				zap.Int("score", record.Score),
			)
		}
	}
}

// SendCustomMessage sends a custom message to all IM configs of a project
func (s *IMService) SendCustomMessage(ctx context.Context, projectID uint64, msg im.NotifyMessage) error {
	configs, err := s.imConfigRepo.ListByProjectID(projectID)
	if err != nil {
		return err
	}
	for _, cfg := range configs {
		if !cfg.Enabled {
			continue
		}
		notifier, ok := s.notifiers[cfg.Type]
		if !ok {
			continue
		}
		if err := notifier.Send(ctx, cfg.WebhookURL, cfg.Secret, msg); err != nil {
			logger.Named("im").Error("send custom message failed", zap.Error(err))
		}
	}
	return nil
}
