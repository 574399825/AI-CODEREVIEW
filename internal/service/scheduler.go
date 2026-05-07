package service

import (
	"context"
	"fmt"
	"time"

	"github.com/go-co-op/gocron/v2"
	"go.uber.org/zap"

	"github.com/ai-codereview/pro/internal/domain"
	"github.com/ai-codereview/pro/internal/infrastructure/im"
	"github.com/ai-codereview/pro/internal/repository"
	"github.com/ai-codereview/pro/pkg/logger"
)

type SchedulerService struct {
	scheduler      gocron.Scheduler
	reportRepo     *repository.ReportConfigRepo
	sentinelRepo   *repository.SentinelRepo
	reviewRepo     *repository.ReviewRepo
	imConfigRepo   *repository.IMConfigRepo
	imSvc          *IMService
}

func NewSchedulerService(
	reportRepo *repository.ReportConfigRepo,
	sentinelRepo *repository.SentinelRepo,
	reviewRepo *repository.ReviewRepo,
	imConfigRepo *repository.IMConfigRepo,
	imSvc *IMService,
) (*SchedulerService, error) {
	s, err := gocron.NewScheduler()
	if err != nil {
		return nil, err
	}
	return &SchedulerService{
		scheduler:    s,
		reportRepo:   reportRepo,
		sentinelRepo: sentinelRepo,
		reviewRepo:   reviewRepo,
		imConfigRepo: imConfigRepo,
		imSvc:        imSvc,
	}, nil
}

// Start loads active jobs from DB and starts the scheduler.
func (s *SchedulerService) Start() error {
	if err := s.loadReports(); err != nil {
		logger.Named("scheduler").Error("load reports failed", zap.Error(err))
	}
	if err := s.loadSentinels(); err != nil {
		logger.Named("scheduler").Error("load sentinels failed", zap.Error(err))
	}
	s.scheduler.Start()
	logger.Named("scheduler").Info("scheduler started")
	return nil
}

func (s *SchedulerService) Stop() {
	_ = s.scheduler.Shutdown()
}

func (s *SchedulerService) loadReports() error {
	configs, err := s.reportRepo.ListActive()
	if err != nil {
		return err
	}
	for _, cfg := range configs {
		c := cfg // capture
		_, err := s.scheduler.NewJob(
			gocron.CronJob(c.CronExpr, false),
			gocron.NewTask(func() { s.runReport(c) }),
			gocron.WithName(fmt.Sprintf("report-%d", c.ID)),
		)
		if err != nil {
			logger.Named("scheduler").Warn("add report job failed",
				zap.Uint64("id", c.ID), zap.Error(err))
		}
	}
	return nil
}

func (s *SchedulerService) loadSentinels() error {
	sentinels, err := s.sentinelRepo.ListActive()
	if err != nil {
		return err
	}
	for _, sen := range sentinels {
		sv := sen // capture
		_, err := s.scheduler.NewJob(
			gocron.CronJob(sv.FrequencyCron, false),
			gocron.NewTask(func() { s.runSentinel(sv) }),
			gocron.WithName(fmt.Sprintf("sentinel-%d", sv.ID)),
		)
		if err != nil {
			logger.Named("scheduler").Warn("add sentinel job failed",
				zap.Uint64("id", sv.ID), zap.Error(err))
		}
	}
	return nil
}

func (s *SchedulerService) runReport(cfg domain.ReportConfig) {
	log := logger.Named("report")
	log.Info("running report", zap.Uint64("id", cfg.ID), zap.String("type", cfg.ReportType))

	ctx := context.Background()
	var projectID uint64
	if cfg.ProjectID != nil {
		projectID = *cfg.ProjectID
	}

	// Determine time window
	var since time.Time
	switch cfg.ReportType {
	case "weekly":
		since = time.Now().AddDate(0, 0, -7)
	case "monthly":
		since = time.Now().AddDate(0, -1, 0)
	default: // daily
		since = time.Now().AddDate(0, 0, -1)
	}

	stats, err := s.reviewRepo.StatsByProject(projectID, since)
	if err != nil {
		log.Error("get stats failed", zap.Error(err))
		return
	}

	trend, _ := s.reviewRepo.TrendByDay(projectID, daysBetween(since, time.Now()))
	members, _ := s.reviewRepo.MemberStats(projectID, since)

	content := buildReportContent(cfg.ReportType, stats, trend, members)
	msg := im.NotifyMessage{
		Title:   fmt.Sprintf("📊 Code Review %s Report", capitalize(cfg.ReportType)),
		Content: content,
		Score:   int(safeFloat(stats["avg_score"])),
	}

	// Send to each recipient IM config
	for _, recipientID := range cfg.Recipients {
		id := parseUint64(recipientID)
		if id == 0 {
			continue
		}
		imCfg, err := s.imConfigRepo.FindByID(id)
		if err != nil {
			continue
		}
		notifiers := map[string]im.Notifier{
			"dingtalk": im.NewDingTalkNotifier(),
			"wecom":    im.NewWeComNotifier(),
			"feishu":   im.NewFeishuNotifier(),
		}
		if n, ok := notifiers[imCfg.Type]; ok {
			if err := n.Send(ctx, imCfg.WebhookURL, imCfg.Secret, msg); err != nil {
				log.Error("send report failed", zap.Error(err))
			}
		}
	}

	// Update last_run_at
	now := time.Now()
	cfg.LastRunAt = &now
	_ = s.reportRepo.Update(&cfg)
}

func (s *SchedulerService) runSentinel(sen domain.Sentinel) {
	log := logger.Named("sentinel")
	log.Info("checking sentinel", zap.Uint64("id", sen.ID), zap.String("name", sen.Name))

	ctx := context.Background()
	since := time.Now().Add(-time.Duration(sen.TimeWindow) * time.Hour)
	stats, err := s.reviewRepo.StatsByProject(sen.ProjectID, since)
	if err != nil {
		log.Error("get stats for sentinel failed", zap.Error(err))
		return
	}

	value := extractMetric(sen.Metric, stats)
	triggered := evaluateCondition(value, sen.Operator, sen.Threshold)

	now := time.Now()
	sen.LastChecked = &now

	if triggered {
		sen.LastTriggered = &now
		_ = s.sentinelRepo.Update(&sen)

		msg := im.NotifyMessage{
			Title: fmt.Sprintf("🚨 Sentinel Alert: %s", sen.Name),
			Content: fmt.Sprintf(
				"**Project:** %s\n**Metric:** %s = %.2f\n**Condition:** %s %.2f\n**Time Window:** %d hours",
				sen.Project.Name, sen.Metric, value, sen.Operator, sen.Threshold, sen.TimeWindow,
			),
			Score: int(value),
		}

		notifiers := map[string]im.Notifier{
			"dingtalk": im.NewDingTalkNotifier(),
			"wecom":    im.NewWeComNotifier(),
			"feishu":   im.NewFeishuNotifier(),
		}

		for _, imConfigID := range sen.IMConfigIDs {
			imCfg, err := s.imConfigRepo.FindByID(uint64(imConfigID))
			if err != nil {
				continue
			}
			if n, ok := notifiers[imCfg.Type]; ok {
				if err := n.Send(ctx, imCfg.WebhookURL, imCfg.Secret, msg); err != nil {
					log.Error("send sentinel alert failed", zap.Error(err))
				}
			}
		}
		log.Warn("sentinel triggered",
			zap.String("name", sen.Name),
			zap.Float64("value", value),
			zap.Float64("threshold", sen.Threshold),
		)
	} else {
		_ = s.sentinelRepo.Update(&sen)
	}
}

// ──────── helpers ────────────────────────────────────────────────────────────

func buildReportContent(reportType string, stats map[string]interface{}, trend, members []map[string]interface{}) string {
	content := fmt.Sprintf("**Period:** %s\n\n", capitalize(reportType))
	content += fmt.Sprintf("**Total Reviews:** %v\n", stats["total"])
	content += fmt.Sprintf("**Average Score:** %.1f\n", safeFloat(stats["avg_score"]))
	content += fmt.Sprintf("**Failed Reviews:** %v\n\n", stats["failed_count"])

	if len(trend) > 0 {
		content += "**Daily Trend (last days):**\n"
		for _, t := range trend {
			content += fmt.Sprintf("- %v: %v reviews, avg score %.1f\n", t["day"], t["total"], safeFloat(t["avg_score"]))
		}
		content += "\n"
	}

	if len(members) > 0 {
		content += "**Top Developers:**\n"
		limit := 5
		if len(members) < limit {
			limit = len(members)
		}
		for _, m := range members[:limit] {
			content += fmt.Sprintf("- %v: %v commits, avg score %.1f\n", m["author"], m["total"], safeFloat(m["avg_score"]))
		}
	}
	return content
}

func extractMetric(metric string, stats map[string]interface{}) float64 {
	switch metric {
	case "avg_score":
		return safeFloat(stats["avg_score"])
	case "commit_count":
		return safeFloat(stats["total"])
	case "failed_count":
		return safeFloat(stats["failed_count"])
	default:
		return 0
	}
}

func evaluateCondition(value float64, operator string, threshold float64) bool {
	switch operator {
	case "lt":
		return value < threshold
	case "lte":
		return value <= threshold
	case "gt":
		return value > threshold
	case "gte":
		return value >= threshold
	case "eq":
		return value == threshold
	default:
		return false
	}
}

func safeFloat(v interface{}) float64 {
	if v == nil {
		return 0
	}
	switch x := v.(type) {
	case float64:
		return x
	case int64:
		return float64(x)
	case int:
		return float64(x)
	default:
		return 0
	}
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	return string(s[0]-32) + s[1:]
}

func daysBetween(a, b time.Time) int {
	return int(b.Sub(a).Hours() / 24)
}

func parseUint64(s string) uint64 {
	var n uint64
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0
		}
		n = n*10 + uint64(c-'0')
	}
	return n
}
