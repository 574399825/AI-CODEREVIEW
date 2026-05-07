package repository

import (
	"github.com/ai-codereview/pro/internal/domain"
)

type ProjectRepo struct{}

func NewProjectRepo() *ProjectRepo { return &ProjectRepo{} }

func (r *ProjectRepo) Create(p *domain.Project) error {
	return DB().Create(p).Error
}

func (r *ProjectRepo) FindByID(id uint64) (*domain.Project, error) {
	var p domain.Project
	err := DB().Preload("Template").Preload("AIConfig").Preload("IMConfigs").First(&p, id).Error
	return &p, err
}

func (r *ProjectRepo) FindByPlatformAndRepo(platform, namespace, repoName string) (*domain.Project, error) {
	var p domain.Project
	err := DB().Preload("Template").Preload("Template.ReviewRules").
		Preload("AIConfig").Preload("IMConfigs").
		Where("platform = ? AND namespace = ? AND repo_name = ?", platform, namespace, repoName).
		First(&p).Error
	return &p, err
}

func (r *ProjectRepo) Update(p *domain.Project) error {
	return DB().Save(p).Error
}

func (r *ProjectRepo) Delete(id uint64) error {
	return DB().Delete(&domain.Project{}, id).Error
}

func (r *ProjectRepo) List(page PageQuery, keyword string) ([]domain.Project, int64, error) {
	var projects []domain.Project
	var total int64
	q := DB().Model(&domain.Project{}).Preload("Template").Preload("AIConfig")
	if keyword != "" {
		q = q.Where("name LIKE ? OR clone_url LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Offset(page.Offset()).Limit(page.Limit()).Order("id DESC").Find(&projects).Error
	return projects, total, err
}

func (r *ProjectRepo) ListEnabled() ([]domain.Project, error) {
	var projects []domain.Project
	err := DB().Preload("Template").Preload("Template.ReviewRules").
		Preload("AIConfig").Preload("IMConfigs").
		Where("enabled = ?", true).Find(&projects).Error
	return projects, err
}
