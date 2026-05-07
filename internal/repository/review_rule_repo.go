package repository

import (
	"github.com/ai-codereview/pro/internal/domain"
)

type ReviewRuleRepo struct{}

func NewReviewRuleRepo() *ReviewRuleRepo { return &ReviewRuleRepo{} }

func (r *ReviewRuleRepo) Create(rule *domain.ReviewRule) error {
	return DB().Create(rule).Error
}

func (r *ReviewRuleRepo) FindByID(id uint64) (*domain.ReviewRule, error) {
	var rule domain.ReviewRule
	err := DB().First(&rule, id).Error
	return &rule, err
}

func (r *ReviewRuleRepo) Update(rule *domain.ReviewRule) error {
	return DB().Save(rule).Error
}

func (r *ReviewRuleRepo) Delete(id uint64) error {
	return DB().Delete(&domain.ReviewRule{}, id).Error
}

func (r *ReviewRuleRepo) ListByTemplateID(templateID uint64) ([]domain.ReviewRule, error) {
	var rules []domain.ReviewRule
	err := DB().Where("template_id = ?", templateID).
		Order("priority DESC").Find(&rules).Error
	return rules, err
}
