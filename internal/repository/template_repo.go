package repository

import (
	"github.com/ai-codereview/pro/internal/domain"
)

type TemplateRepo struct{}

func NewTemplateRepo() *TemplateRepo { return &TemplateRepo{} }

func (r *TemplateRepo) Create(t *domain.ProjectTemplate) error {
	return DB().Create(t).Error
}

func (r *TemplateRepo) FindByID(id uint64) (*domain.ProjectTemplate, error) {
	var t domain.ProjectTemplate
	err := DB().Preload("ReviewRules").First(&t, id).Error
	return &t, err
}

func (r *TemplateRepo) Update(t *domain.ProjectTemplate) error {
	return DB().Save(t).Error
}

func (r *TemplateRepo) Delete(id uint64) error {
	return DB().Delete(&domain.ProjectTemplate{}, id).Error
}

func (r *TemplateRepo) List(page PageQuery) ([]domain.ProjectTemplate, int64, error) {
	var templates []domain.ProjectTemplate
	var total int64
	q := DB().Model(&domain.ProjectTemplate{})
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Offset(page.Offset()).Limit(page.Limit()).Order("id DESC").Find(&templates).Error
	return templates, total, err
}
