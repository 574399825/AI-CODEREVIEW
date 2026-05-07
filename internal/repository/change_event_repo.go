package repository

import (
	"github.com/ai-codereview/pro/internal/domain"
	"github.com/ai-codereview/pro/pkg/database"
)

type ChangeEventRepo struct{}

func NewChangeEventRepo() *ChangeEventRepo { return &ChangeEventRepo{} }

func (r *ChangeEventRepo) Create(e *domain.ChangeEvent) error {
	return database.DB.Create(e).Error
}

func (r *ChangeEventRepo) FindByID(id uint64) (*domain.ChangeEvent, error) {
	var e domain.ChangeEvent
	err := database.DB.Preload("Project").First(&e, id).Error
	return &e, err
}

func (r *ChangeEventRepo) UpdateStatus(id uint64, status string) error {
	return database.DB.Model(&domain.ChangeEvent{}).Where("id = ?", id).
		Update("status", status).Error
}

type ChangeEventQuery struct {
	PageQuery
	ProjectID uint64
	Status    string
}

func (r *ChangeEventRepo) List(q ChangeEventQuery) ([]domain.ChangeEvent, int64, error) {
	db := database.DB.Model(&domain.ChangeEvent{}).Preload("Project")
	if q.ProjectID > 0 {
		db = db.Where("project_id = ?", q.ProjectID)
	}
	if q.Status != "" {
		db = db.Where("status = ?", q.Status)
	}

	var total int64
	db.Count(&total)

	var list []domain.ChangeEvent
	err := db.Order("created_at DESC").
		Offset(q.Offset()).Limit(q.Limit()).
		Find(&list).Error
	return list, total, err
}
