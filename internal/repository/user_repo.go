package repository

import (
	"github.com/ai-codereview/pro/internal/domain"
)

type UserRepo struct{}

func NewUserRepo() *UserRepo { return &UserRepo{} }

func (r *UserRepo) Create(u *domain.User) error {
	return DB().Create(u).Error
}

func (r *UserRepo) FindByID(id uint64) (*domain.User, error) {
	var u domain.User
	err := DB().Preload("Role").First(&u, id).Error
	return &u, err
}

func (r *UserRepo) FindByUsername(username string) (*domain.User, error) {
	var u domain.User
	err := DB().Preload("Role").Where("username = ?", username).First(&u).Error
	return &u, err
}

func (r *UserRepo) FindByEmail(email string) (*domain.User, error) {
	var u domain.User
	err := DB().Preload("Role").Where("email = ?", email).First(&u).Error
	return &u, err
}

func (r *UserRepo) Update(u *domain.User) error {
	return DB().Save(u).Error
}

func (r *UserRepo) Delete(id uint64) error {
	return DB().Delete(&domain.User{}, id).Error
}

func (r *UserRepo) List(page PageQuery, keyword string) ([]domain.User, int64, error) {
	var users []domain.User
	var total int64
	q := DB().Model(&domain.User{}).Preload("Role")
	if keyword != "" {
		q = q.Where("username LIKE ? OR email LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Offset(page.Offset()).Limit(page.Limit()).Order("id DESC").Find(&users).Error
	return users, total, err
}
