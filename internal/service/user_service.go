package service

import (
	"errors"

	"github.com/ai-codereview/pro/internal/domain"
	"github.com/ai-codereview/pro/internal/repository"
	"github.com/ai-codereview/pro/pkg/utils"
)

var ErrUserExists = errors.New("username or email already exists")

type UserService struct {
	userRepo *repository.UserRepo
}

func NewUserService(userRepo *repository.UserRepo) *UserService {
	return &UserService{userRepo: userRepo}
}

func (s *UserService) Create(username, email, password string, roleID *uint64) (*domain.User, error) {
	if _, err := s.userRepo.FindByUsername(username); err == nil {
		return nil, ErrUserExists
	}

	hash, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}
	user := &domain.User{
		Username:     username,
		Email:        email,
		PasswordHash: hash,
		RoleID:       roleID,
		IsActive:     true,
	}
	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) GetByID(id uint64) (*domain.User, error) {
	return s.userRepo.FindByID(id)
}

func (s *UserService) Update(id uint64, req UpdateUserReq) (*domain.User, error) {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.Password != "" {
		hash, err := utils.HashPassword(req.Password)
		if err != nil {
			return nil, err
		}
		user.PasswordHash = hash
	}
	if req.RoleID != nil {
		user.RoleID = req.RoleID
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}
	return user, s.userRepo.Update(user)
}

func (s *UserService) Delete(id uint64) error {
	return s.userRepo.Delete(id)
}

func (s *UserService) List(page repository.PageQuery, keyword string) ([]domain.User, int64, error) {
	return s.userRepo.List(page, keyword)
}

type UpdateUserReq struct {
	Email    string
	Password string
	RoleID   *uint64
	IsActive *bool
}
