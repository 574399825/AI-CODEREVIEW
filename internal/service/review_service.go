package service

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"go.uber.org/zap"

	aiinfra "github.com/ai-codereview/pro/internal/infrastructure/ai"
	gitinfra "github.com/ai-codereview/pro/internal/infrastructure/git"
	iminfra "github.com/ai-codereview/pro/internal/infrastructure/im"
	"github.com/ai-codereview/pro/internal/domain"
	"github.com/ai-codereview/pro/internal/repository"
	"github.com/ai-codereview/pro/pkg/config"
	"github.com/ai-codereview/pro/pkg/logger"
	"github.com/ai-codereview/pro/pkg/utils"
)

// ReviewJob represents a single async review task
type ReviewJob struct {
	Event   *gitinfra.WebhookEvent
	Project *domain.Project
}

type ReviewService struct {
	reviewRepo  *repository.ReviewRepo
	projectRepo *repository.ProjectRepo
	gitRegistry *gitinfra.Registry
	imSvc       *IMService
	cfg         *config.ReviewConfig
	queue       chan ReviewJob
}

func NewReviewService(
	reviewRepo *repository.ReviewRepo,
	projectRepo *repository.ProjectRepo,
	gitRegistry *gitinfra.Registry,
	imSvc *IMService,
	cfg *config.ReviewConfig,
) *ReviewService {
	svc := &ReviewService{
		reviewRepo:  reviewRepo,
		projectRepo: projectRepo,
		gitRegistry: gitRegistry,
		imSvc:       imSvc,
		cfg:         cfg,
		queue:       make(chan ReviewJob, cfg.QueueSize),
	}
	svc.startWorkers()
	return svc
}

func (s *ReviewService) startWorkers() {
	workers := s.cfg.AsyncWorkers
	if workers <= 0 {
		workers = 3
	}
	for i := 0; i < workers; i++ {
		go func() {
			for job := range s.queue {
				s.processJob(job)
			}
		}()
	}
}

// EnqueueWebhookEvent finds the matching project and enqueues a review job
func (s *ReviewService) EnqueueWebhookEvent(event *gitinfra.WebhookEvent) error {
	project, err := s.projectRepo.FindByPlatformAndRepo(
		event.Platform, event.Namespace, event.RepoName)
	if err != nil {
		return fmt.Errorf("project not found for %s/%s/%s: %w",
			event.Platform, event.Namespace, event.RepoName, err)
	}
	if !project.Enabled {
		return nil
	}

	// Create a pending record first
	record := &domain.ReviewRecord{
		ProjectID:   project.ID,
		EventType:   string(event.EventType),
		CommitSHA:   event.CommitSHA,
		MRID:        event.MRID,
		Branch:      event.Branch,
		Author:      event.Author,
		AuthorEmail: event.AuthorEmail,
		Status:      "pending",
		ReviewType:  "normal",
	}
	if err := s.reviewRepo.Create(record); err != nil {
		return err
	}

	s.queue <- ReviewJob{Event: event, Project: project}
	return nil
}

func (s *ReviewService) processJob(job ReviewJob) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	event := job.Event
	project := job.Project

	start := time.Now()
	log := logger.Named("review")

	// Find latest record for this commit/mr
	records, _, _ := s.reviewRepo.List(repository.ReviewListQuery{
		ProjectID: project.ID,
		Status:    "pending",
	})
	var record *domain.ReviewRecord
	for i := range records {
		if records[i].CommitSHA == event.CommitSHA {
			record = &records[i]
			break
		}
	}
	if record == nil {
		log.Warn("review record not found", zap.String("sha", event.CommitSHA))
		return
	}

	_ = s.reviewRepo.UpdateStatus(record.ID, "processing")

	// Get AI config
	aiCfg := project.AIConfig
	if aiCfg == nil {
		log.Error("no AI config for project", zap.Uint64("project_id", project.ID))
		_ = s.reviewRepo.UpdateStatus(record.ID, "failed")
		return
	}

	reviewer, err := aiinfra.Factory(aiCfg)
	if err != nil {
		log.Error("create AI reviewer failed", zap.Error(err))
		_ = s.reviewRepo.UpdateStatus(record.ID, "failed")
		return
	}

	// Get git adapter
	adapter, ok := s.gitRegistry.Get(event.Platform)
	if !ok {
		log.Error("git adapter not found", zap.String("platform", event.Platform))
		_ = s.reviewRepo.UpdateStatus(record.ID, "failed")
		return
	}

	// Extract git server base URL from repo URL
	baseURL := extractBaseURL(project.CloneURL, event.Platform)

	// Fetch diff
	diffs, err := adapter.GetDiff(ctx, baseURL, project.Token,
		event.Namespace, event.RepoName, event.CommitSHA)
	if err != nil {
		log.Error("get diff failed", zap.Error(err))
		record.Status = "failed"
		record.ErrorMsg = err.Error()
		_ = s.reviewRepo.Update(record)
		return
	}

	// Filter and build diff text
	diffText := buildFilteredDiff(diffs, project)
	if strings.TrimSpace(diffText) == "" {
		record.Status = "completed"
		record.Summary = "No relevant code changes to review."
		record.Score = 100
		_ = s.reviewRepo.Update(record)
		return
	}

	// Build prompt
	prompt := buildPrompt(project, diffs)

	// Call AI
	result, err := reviewer.Review(ctx, prompt, diffText)
	if err != nil {
		log.Error("AI review failed", zap.Error(err))
		record.Status = "failed"
		record.ErrorMsg = err.Error()
		_ = s.reviewRepo.Update(record)
		return
	}

	duration := int(time.Since(start).Milliseconds())

	// Update record
	record.Status = "completed"
	record.Score = result.Score
	record.Summary = result.Summary
	record.AIProvider = aiCfg.Provider
	record.AIModel = aiCfg.Model
	record.TokensUsed = result.TokensUsed
	record.DurationMs = duration
	_ = s.reviewRepo.Update(record)

	// Save comments
	var comments []domain.ReviewComment
	for _, issue := range result.Issues {
		comments = append(comments, domain.ReviewComment{
			RecordID:   record.ID,
			FilePath:   issue.File,
			LineNumber: issue.Line,
			Content:    fmt.Sprintf("**[%s]** %s\n\n💡 %s", strings.ToUpper(issue.Severity), issue.Description, issue.Suggestion),
			Severity:   issue.Severity,
			Category:   issue.Category,
		})
	}
	_ = s.reviewRepo.CreateComments(comments)

	// Post comment back to git platform
	commentBody := buildGitComment(result)
	if err := adapter.PostComment(ctx, baseURL, project.Token,
		event.Namespace, event.RepoName, event.CommitSHA, commentBody); err != nil {
		log.Warn("post git comment failed", zap.Error(err))
	}

	// IM notification
	s.imSvc.NotifyIfNeeded(ctx, project, record)

	log.Info("review completed",
		zap.Uint64("record_id", record.ID),
		zap.Int("score", record.Score),
		zap.Int("duration_ms", duration),
	)
}

// TriggerManualReview allows an admin to manually trigger a review for a specific commit.
func (s *ReviewService) TriggerManualReview(projectID uint64, commitSHA, branch, author, authorEmail, eventType string) error {
	project, err := s.projectRepo.FindByID(projectID)
	if err != nil {
		return fmt.Errorf("project not found: %w", err)
	}
	if !project.Enabled {
		return fmt.Errorf("project is disabled")
	}
	if eventType == "" {
		eventType = "push"
	}

	event := &gitinfra.WebhookEvent{
		Platform:    project.Platform,
		EventType:   gitinfra.EventType(eventType),
		Namespace:   project.Namespace,
		RepoName:    project.RepoName,
		RepoURL:     project.CloneURL,
		Branch:      branch,
		CommitSHA:   commitSHA,
		Author:      author,
		AuthorEmail: authorEmail,
	}

	record := &domain.ReviewRecord{
		ProjectID:   project.ID,
		EventType:   eventType,
		CommitSHA:   commitSHA,
		Branch:      branch,
		Author:      author,
		AuthorEmail: authorEmail,
		Status:      "pending",
		ReviewType:  "normal",
	}
	if err := s.reviewRepo.Create(record); err != nil {
		return err
	}

	s.queue <- ReviewJob{Event: event, Project: project}
	return nil
}

// TriggerDeepReview performs a deep analysis of the full project history
func (s *ReviewService) TriggerDeepReview(ctx context.Context, recordID uint64) error {
	record, err := s.reviewRepo.FindByID(recordID)
	if err != nil {
		return err
	}
	project, err := s.projectRepo.FindByID(record.ProjectID)
	if err != nil {
		return err
	}

	go s.runDeepReview(context.Background(), record, project)
	return nil
}

func (s *ReviewService) runDeepReview(ctx context.Context, record *domain.ReviewRecord, project *domain.Project) {
	log := logger.Named("deep-review")

	aiCfg := project.AIConfig
	if aiCfg == nil {
		log.Error("no AI config", zap.Uint64("project_id", project.ID))
		return
	}
	reviewer, err := aiinfra.Factory(aiCfg)
	if err != nil {
		log.Error("create reviewer failed", zap.Error(err))
		return
	}

	adapter, ok := s.gitRegistry.Get(project.Platform)
	if !ok {
		log.Error("git adapter not found", zap.String("platform", project.Platform))
		return
	}

	baseURL := extractBaseURL(project.CloneURL, project.Platform)
	files, err := adapter.GetFileTree(ctx, baseURL, project.Token,
		project.Namespace, project.RepoName, record.Branch)
	if err != nil {
		log.Error("get file tree failed", zap.Error(err))
		return
	}

	maxFiles := s.cfg.DeepReviewMaxFiles
	if maxFiles <= 0 {
		maxFiles = 50
	}
	if len(files) > maxFiles {
		files = files[:maxFiles]
	}

	fileList := strings.Join(files, "\n")
	prompt := getDeepReviewPrompt(project)
	diff := fmt.Sprintf("## Project File Tree\n\n%s\n\n## Latest Commit SHA\n%s",
		fileList, record.CommitSHA)

	result, err := reviewer.Review(ctx, prompt, diff)
	if err != nil {
		log.Error("deep review AI call failed", zap.Error(err))
		return
	}

	deepRecord := &domain.ReviewRecord{
		ProjectID:   project.ID,
		EventType:   record.EventType,
		CommitSHA:   record.CommitSHA,
		Branch:      record.Branch,
		Author:      record.Author,
		AuthorEmail: record.AuthorEmail,
		Score:       result.Score,
		Summary:     result.Summary,
		Status:      "completed",
		ReviewType:  "deep",
		AIProvider:  aiCfg.Provider,
		AIModel:     aiCfg.Model,
		TokensUsed:  result.TokensUsed,
	}
	_ = s.reviewRepo.Create(deepRecord)

	var comments []domain.ReviewComment
	for _, issue := range result.Issues {
		comments = append(comments, domain.ReviewComment{
			RecordID:   deepRecord.ID,
			FilePath:   issue.File,
			LineNumber: issue.Line,
			Content:    fmt.Sprintf("**[%s]** %s\n\n💡 %s", strings.ToUpper(issue.Severity), issue.Description, issue.Suggestion),
			Severity:   issue.Severity,
			Category:   issue.Category,
		})
	}
	_ = s.reviewRepo.CreateComments(comments)

	log.Info("deep review completed",
		zap.Uint64("record_id", deepRecord.ID),
		zap.Int("score", deepRecord.Score),
	)
}

// ────────────────── helpers ──────────────────

func buildFilteredDiff(diffs []gitinfra.FileDiff, project *domain.Project) string {
	var sb strings.Builder
	for _, d := range diffs {
		if !shouldReviewFile(d.FilePath, project) {
			continue
		}
		if d.IsDeleted {
			continue
		}
		sb.WriteString(fmt.Sprintf("### %s\n```diff\n%s\n```\n\n", d.FilePath, d.Diff))
	}
	return sb.String()
}

func shouldReviewFile(filePath string, project *domain.Project) bool {
	if project.Template == nil {
		return true
	}
	exts := project.Template.FileExtensions
	if len(exts) == 0 {
		return true
	}
	ext := strings.ToLower(filepath.Ext(filePath))
	for _, e := range exts {
		if strings.ToLower(e) == ext {
			return true
		}
	}
	return false
}

func buildPrompt(project *domain.Project, diffs []gitinfra.FileDiff) string {
	// Use project-level custom prompt if set, else fall back to template prompt
	base := project.CustomPrompt
	if base == "" && project.Template != nil {
		base = project.Template.BasePrompt
	}
	if base == "" {
		base = defaultPrompt()
	}

	// Inject rule-based prompts
	if project.Template != nil && len(project.Template.ReviewRules) > 0 {
		injected := collectInjectedPrompts(diffs, project.Template.ReviewRules)
		if injected != "" {
			base = base + "\n\n## Additional Review Guidelines\n" + injected
		}
	}
	return base
}

func collectInjectedPrompts(diffs []gitinfra.FileDiff, rules []domain.ReviewRule) string {
	seen := make(map[string]bool)
	var parts []string
	for _, diff := range diffs {
		for _, rule := range rules {
			if seen[rule.InjectPrompt] {
				continue
			}
			if matchRule(diff.FilePath, rule) {
				seen[rule.InjectPrompt] = true
				parts = append(parts, fmt.Sprintf("- [%s] %s", rule.Name, rule.InjectPrompt))
			}
		}
	}
	return strings.Join(parts, "\n")
}

func matchRule(filePath string, rule domain.ReviewRule) bool {
	if rule.FileExtension != "" {
		ext := strings.ToLower(filepath.Ext(filePath))
		if strings.ToLower(rule.FileExtension) == ext {
			return true
		}
	}
	if rule.PathPattern != "" {
		return utils.MatchGlob(rule.PathPattern, filePath)
	}
	return false
}

func buildGitComment(result *aiinfra.ReviewResult) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("## 🤖 AI Code Review\n\n**Score: %d/100**\n\n", result.Score))
	sb.WriteString(fmt.Sprintf("**Summary:** %s\n\n", result.Summary))

	if len(result.Issues) > 0 {
		sb.WriteString("### Issues Found\n\n")
		for _, issue := range result.Issues {
			icon := severityIcon(issue.Severity)
			sb.WriteString(fmt.Sprintf("%s **[%s]** `%s:%d` — %s\n\n> 💡 %s\n\n",
				icon, strings.ToUpper(issue.Severity), issue.File, issue.Line,
				issue.Description, issue.Suggestion))
		}
	}
	return sb.String()
}

func severityIcon(severity string) string {
	switch severity {
	case "critical":
		return "🔴"
	case "major":
		return "🟠"
	case "minor":
		return "🟡"
	default:
		return "🔵"
	}
}

func getDeepReviewPrompt(project *domain.Project) string {
	base := project.CustomPrompt
	if base == "" && project.Template != nil {
		base = project.Template.BasePrompt
	}
	if base == "" {
		base = defaultPrompt()
	}
	return base + "\n\nThis is a DEEP REVIEW of the entire project. Analyze the overall code structure, architecture, and identify systemic issues."
}

func defaultPrompt() string {
	return `You are an expert code reviewer. Please review the following code changes and provide:
1. A score from 0 to 100 (100 = perfect)
2. A brief summary of the overall quality
3. A list of specific issues with severity levels

Respond in this exact JSON format:
{
  "score": <number>,
  "summary": "<string>",
  "issues": [
    {
      "severity": "critical|major|minor|info",
      "category": "<security|performance|style|logic|maintainability>",
      "file": "<file path>",
      "line": <line number>,
      "description": "<issue description>",
      "suggestion": "<improvement suggestion>"
    }
  ]
}`
}

func extractBaseURL(cloneURL, platform string) string {
	switch platform {
	case "github":
		return "https://github.com"
	case "gitee":
		return "https://gitee.com"
	default:
		// For GitLab / Gitea self-hosted, derive from clone URL
		// e.g. https://gitlab.example.com/ns/repo.git → https://gitlab.example.com
		u := cloneURL
		u = strings.TrimSuffix(u, ".git")
		// Remove last two path components (namespace/repo)
		parts := strings.Split(u, "/")
		if len(parts) >= 3 {
			return strings.Join(parts[:len(parts)-2], "/")
		}
		return u
	}
}

// Ensure iminfra is used (imported for future use)
var _ = iminfra.DingTalkNotifier{}
