package repository

import (
	"gorm.io/gorm"

	"github.com/ai-codereview/pro/internal/domain"
)

type AIConfigRepo struct{}

func NewAIConfigRepo() *AIConfigRepo { return &AIConfigRepo{} }

func (r *AIConfigRepo) Create(c *domain.AIConfig) error {
	return DB().Create(c).Error
}

func (r *AIConfigRepo) FindByID(id uint64) (*domain.AIConfig, error) {
	var c domain.AIConfig
	err := DB().First(&c, id).Error
	return &c, err
}

func (r *AIConfigRepo) FindDefault() (*domain.AIConfig, error) {
	var c domain.AIConfig
	err := DB().Where("is_default = ?", true).First(&c).Error
	return &c, err
}

func (r *AIConfigRepo) Update(c *domain.AIConfig) error {
	return DB().Save(c).Error
}

func (r *AIConfigRepo) Delete(id uint64) error {
	return DB().Delete(&domain.AIConfig{}, id).Error
}

func (r *AIConfigRepo) List() ([]domain.AIConfig, error) {
	var configs []domain.AIConfig
	err := DB().Order("id ASC").Find(&configs).Error
	return configs, err
}

func (r *AIConfigRepo) SetDefault(id uint64) error {
	return DB().Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&domain.AIConfig{}).Where("1=1").Update("is_default", false).Error; err != nil {
			return err
		}
		return tx.Model(&domain.AIConfig{}).Where("id = ?", id).Update("is_default", true).Error
	})
}

// IMConfigRepo

type IMConfigRepo struct{}

func NewIMConfigRepo() *IMConfigRepo { return &IMConfigRepo{} }

func (r *IMConfigRepo) Create(c *domain.IMConfig) error {
	return DB().Create(c).Error
}

func (r *IMConfigRepo) FindByID(id uint64) (*domain.IMConfig, error) {
	var c domain.IMConfig
	err := DB().First(&c, id).Error
	return &c, err
}

func (r *IMConfigRepo) Update(c *domain.IMConfig) error {
	return DB().Save(c).Error
}

func (r *IMConfigRepo) Delete(id uint64) error {
	return DB().Delete(&domain.IMConfig{}, id).Error
}

func (r *IMConfigRepo) ListByProjectID(projectID uint64) ([]domain.IMConfig, error) {
	var configs []domain.IMConfig
	err := DB().Where("project_id = ? AND enabled = ?", projectID, true).Find(&configs).Error
	return configs, err
}

// ReportConfigRepo

type ReportConfigRepo struct{}

func NewReportConfigRepo() *ReportConfigRepo { return &ReportConfigRepo{} }

func (r *ReportConfigRepo) Create(c *domain.ReportConfig) error {
	return DB().Create(c).Error
}

func (r *ReportConfigRepo) FindByID(id uint64) (*domain.ReportConfig, error) {
	var c domain.ReportConfig
	err := DB().First(&c, id).Error
	return &c, err
}

func (r *ReportConfigRepo) Update(c *domain.ReportConfig) error {
	return DB().Save(c).Error
}

func (r *ReportConfigRepo) Delete(id uint64) error {
	return DB().Delete(&domain.ReportConfig{}, id).Error
}

func (r *ReportConfigRepo) ListActive() ([]domain.ReportConfig, error) {
	var configs []domain.ReportConfig
	err := DB().Where("is_active = ?", true).Find(&configs).Error
	return configs, err
}

func (r *ReportConfigRepo) List(page PageQuery) ([]domain.ReportConfig, int64, error) {
	var configs []domain.ReportConfig
	var total int64
	q := DB().Model(&domain.ReportConfig{})
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Offset(page.Offset()).Limit(page.Limit()).Order("id DESC").Find(&configs).Error
	return configs, total, err
}

// SentinelRepo

type SentinelRepo struct{}

func NewSentinelRepo() *SentinelRepo { return &SentinelRepo{} }

func (r *SentinelRepo) Create(s *domain.Sentinel) error {
	return DB().Create(s).Error
}

func (r *SentinelRepo) FindByID(id uint64) (*domain.Sentinel, error) {
	var s domain.Sentinel
	err := DB().Preload("Project").First(&s, id).Error
	return &s, err
}

func (r *SentinelRepo) Update(s *domain.Sentinel) error {
	return DB().Save(s).Error
}

func (r *SentinelRepo) Delete(id uint64) error {
	return DB().Delete(&domain.Sentinel{}, id).Error
}

func (r *SentinelRepo) ListActive() ([]domain.Sentinel, error) {
	var sentinels []domain.Sentinel
	err := DB().Preload("Project").Where("is_active = ?", true).Find(&sentinels).Error
	return sentinels, err
}

func (r *SentinelRepo) List(page PageQuery, projectID uint64) ([]domain.Sentinel, int64, error) {
	var sentinels []domain.Sentinel
	var total int64
	q := DB().Model(&domain.Sentinel{}).Preload("Project")
	if projectID > 0 {
		q = q.Where("project_id = ?", projectID)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Offset(page.Offset()).Limit(page.Limit()).Order("id DESC").Find(&sentinels).Error
	return sentinels, total, err
}
