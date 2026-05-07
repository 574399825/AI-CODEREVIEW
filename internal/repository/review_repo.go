package repository

import (
	"time"

	"github.com/ai-codereview/pro/internal/domain"
)

type ReviewRepo struct{}

func NewReviewRepo() *ReviewRepo { return &ReviewRepo{} }

func (r *ReviewRepo) Create(rec *domain.ReviewRecord) error {
	return DB().Create(rec).Error
}

func (r *ReviewRepo) FindByID(id uint64) (*domain.ReviewRecord, error) {
	var rec domain.ReviewRecord
	err := DB().Preload("Project").Preload("Comments").First(&rec, id).Error
	return &rec, err
}

func (r *ReviewRepo) Update(rec *domain.ReviewRecord) error {
	return DB().Save(rec).Error
}

func (r *ReviewRepo) UpdateStatus(id uint64, status string) error {
	return DB().Model(&domain.ReviewRecord{}).Where("id = ?", id).
		Update("status", status).Error
}

type ReviewListQuery struct {
	PageQuery
	ProjectID uint64
	EventType string
	Author    string
	Status    string
	StartTime *time.Time
	EndTime   *time.Time
}

func (r *ReviewRepo) List(q ReviewListQuery) ([]domain.ReviewRecord, int64, error) {
	var records []domain.ReviewRecord
	var total int64
	db := DB().Model(&domain.ReviewRecord{}).Preload("Project")
	if q.ProjectID > 0 {
		db = db.Where("project_id = ?", q.ProjectID)
	}
	if q.EventType != "" {
		db = db.Where("event_type = ?", q.EventType)
	}
	if q.Author != "" {
		db = db.Where("author LIKE ?", "%"+q.Author+"%")
	}
	if q.Status != "" {
		db = db.Where("status = ?", q.Status)
	}
	if q.StartTime != nil {
		db = db.Where("created_at >= ?", q.StartTime)
	}
	if q.EndTime != nil {
		db = db.Where("created_at <= ?", q.EndTime)
	}
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := db.Offset(q.Offset()).Limit(q.Limit()).Order("id DESC").Find(&records).Error
	return records, total, err
}

func (r *ReviewRepo) CreateComments(comments []domain.ReviewComment) error {
	if len(comments) == 0 {
		return nil
	}
	return DB().CreateInBatches(comments, 100).Error
}

// StatsByProject 按项目聚合统计（总数、平均分）
func (r *ReviewRepo) StatsByProject(projectID uint64, since time.Time) (map[string]interface{}, error) {
	type stat struct {
		Total   int64   `json:"total"`
		AvgScore float64 `json:"avg_score"`
		MaxScore int     `json:"max_score"`
		MinScore int     `json:"min_score"`
	}
	var s stat
	err := DB().Model(&domain.ReviewRecord{}).
		Select("COUNT(*) as total, AVG(score) as avg_score, MAX(score) as max_score, MIN(score) as min_score").
		Where("project_id = ? AND status = ? AND created_at >= ?", projectID, "completed", since).
		Scan(&s).Error
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"total":     s.Total,
		"avg_score": s.AvgScore,
		"max_score": s.MaxScore,
		"min_score": s.MinScore,
	}, nil
}

// TrendByDay 按天统计审查数量与平均分
func (r *ReviewRepo) TrendByDay(projectID uint64, days int) ([]map[string]interface{}, error) {
	type row struct {
		Day      string  `json:"day"`
		Total    int64   `json:"total"`
		AvgScore float64 `json:"avg_score"`
	}
	var rows []row
	q := DB().Model(&domain.ReviewRecord{}).
		Select("DATE(created_at) as day, COUNT(*) as total, AVG(score) as avg_score").
		Where("status = ? AND created_at >= DATE_SUB(NOW(), INTERVAL ? DAY)", "completed", days).
		Group("DATE(created_at)").Order("day ASC")
	if projectID > 0 {
		q = q.Where("project_id = ?", projectID)
	}
	if err := q.Scan(&rows).Error; err != nil {
		return nil, err
	}
	result := make([]map[string]interface{}, len(rows))
	for i, r := range rows {
		result[i] = map[string]interface{}{
			"day":       r.Day,
			"total":     r.Total,
			"avg_score": r.AvgScore,
		}
	}
	return result, nil
}

// MemberStats 开发者行为统计
func (r *ReviewRepo) MemberStats(projectID uint64, since time.Time) ([]map[string]interface{}, error) {
	type row struct {
		Author      string  `json:"author"`
		AuthorEmail string  `json:"author_email"`
		Total       int64   `json:"total"`
		AvgScore    float64 `json:"avg_score"`
	}
	var rows []row
	q := DB().Model(&domain.ReviewRecord{}).
		Select("author, author_email, COUNT(*) as total, AVG(score) as avg_score").
		Where("status = ? AND created_at >= ?", "completed", since).
		Group("author, author_email").Order("total DESC")
	if projectID > 0 {
		q = q.Where("project_id = ?", projectID)
	}
	if err := q.Scan(&rows).Error; err != nil {
		return nil, err
	}
	result := make([]map[string]interface{}, len(rows))
	for i, r := range rows {
		result[i] = map[string]interface{}{
			"author":       r.Author,
			"author_email": r.AuthorEmail,
			"total":        r.Total,
			"avg_score":    r.AvgScore,
		}
	}
	return result, nil
}

// OverviewStats 全局总览统计
func (r *ReviewRepo) OverviewStats() (map[string]interface{}, error) {
	type stat struct {
		Total       int64   `json:"total"`
		TodayTotal  int64   `json:"today_total"`
		AvgScore    float64 `json:"avg_score"`
		FailedCount int64   `json:"failed_count"`
	}
	var s stat
	DB().Model(&domain.ReviewRecord{}).
		Select("COUNT(*) as total, AVG(CASE WHEN status='completed' THEN score END) as avg_score, SUM(CASE WHEN status='failed' THEN 1 ELSE 0 END) as failed_count").
		Scan(&s)
	DB().Model(&domain.ReviewRecord{}).
		Where("DATE(created_at) = CURDATE()").
		Count(&s.TodayTotal)
	return map[string]interface{}{
		"total":        s.Total,
		"today_total":  s.TodayTotal,
		"avg_score":    s.AvgScore,
		"failed_count": s.FailedCount,
	}, nil
}

// SeverityDistribution 问题严重程度分布
func (r *ReviewRepo) SeverityDistribution(projectID uint64, since time.Time) ([]map[string]interface{}, error) {
	type row struct {
		Severity string `json:"severity"`
		Count    int64  `json:"count"`
	}
	var rows []row
	q := DB().Model(&domain.ReviewComment{}).
		Select("severity, COUNT(*) as count").
		Joins("JOIN review_records ON review_records.id = review_comments.record_id").
		Where("review_records.status = ? AND review_records.created_at >= ?", "completed", since).
		Group("severity")
	if projectID > 0 {
		q = q.Where("review_records.project_id = ?", projectID)
	}
	if err := q.Scan(&rows).Error; err != nil {
		return nil, err
	}
	result := make([]map[string]interface{}, len(rows))
	for i, r := range rows {
		result[i] = map[string]interface{}{
			"severity": r.Severity,
			"count":    r.Count,
		}
	}
	return result, nil
}
