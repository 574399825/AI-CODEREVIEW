package repository

import (
	"time"

	"github.com/ai-codereview/pro/internal/domain"
)

type LogRepo struct{}

func NewLogRepo() *LogRepo { return &LogRepo{} }

func (r *LogRepo) Create(l *domain.Log) error {
	return DB().Create(l).Error
}

type LogListQuery struct {
	PageQuery
	Level     string
	Module    string
	Keyword   string
	StartTime *time.Time
	EndTime   *time.Time
}

func (r *LogRepo) List(q LogListQuery) ([]domain.Log, int64, error) {
	var logs []domain.Log
	var total int64
	db := DB().Model(&domain.Log{})
	if q.Level != "" {
		db = db.Where("level = ?", q.Level)
	}
	if q.Module != "" {
		db = db.Where("module = ?", q.Module)
	}
	if q.Keyword != "" {
		db = db.Where("message LIKE ?", "%"+q.Keyword+"%")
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
	err := db.Offset(q.Offset()).Limit(q.Limit()).Order("id DESC").Find(&logs).Error
	return logs, total, err
}

func (r *LogRepo) CleanBefore(t time.Time) (int64, error) {
	result := DB().Where("created_at < ?", t).Delete(&domain.Log{})
	return result.RowsAffected, result.Error
}
