package repository

import (
	"github.com/ai-codereview/pro/internal/domain"
)

type RoleRepo struct{}

func NewRoleRepo() *RoleRepo { return &RoleRepo{} }

func (r *RoleRepo) Create(role *domain.Role) error {
	return DB().Create(role).Error
}

func (r *RoleRepo) FindByID(id uint64) (*domain.Role, error) {
	var role domain.Role
	err := DB().First(&role, id).Error
	return &role, err
}

func (r *RoleRepo) FindByName(name string) (*domain.Role, error) {
	var role domain.Role
	err := DB().Where("name = ?", name).First(&role).Error
	return &role, err
}

func (r *RoleRepo) Update(role *domain.Role) error {
	return DB().Save(role).Error
}

func (r *RoleRepo) Delete(id uint64) error {
	return DB().Delete(&domain.Role{}, id).Error
}

func (r *RoleRepo) List() ([]domain.Role, error) {
	var roles []domain.Role
	err := DB().Order("id ASC").Find(&roles).Error
	return roles, err
}
