package service

import (
	"github.com/ai-codereview/pro/internal/domain"
	"github.com/ai-codereview/pro/internal/repository"
)

type ProjectService struct {
	projectRepo *repository.ProjectRepo
}

func NewProjectService(projectRepo *repository.ProjectRepo) *ProjectService {
	return &ProjectService{projectRepo: projectRepo}
}

func (s *ProjectService) Create(req CreateProjectReq) (*domain.Project, error) {
	p := &domain.Project{
		Name:          req.Name,
		Platform:      req.Platform,
		CloneURL:      req.CloneURL,
		Namespace:     req.Namespace,
		RepoName:      req.RepoName,
		Token:         req.Token,
		WebhookSecret: req.WebhookSecret,
		TemplateID:    req.TemplateID,
		AIConfigID:    req.AIConfigID,
		CustomPrompt:  req.CustomPrompt,
		Enabled:       true,
	}
	return p, s.projectRepo.Create(p)
}

func (s *ProjectService) GetByID(id uint64) (*domain.Project, error) {
	return s.projectRepo.FindByID(id)
}

func (s *ProjectService) Update(id uint64, req CreateProjectReq) (*domain.Project, error) {
	p, err := s.projectRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	p.Name = req.Name
	p.Platform = req.Platform
	p.CloneURL = req.CloneURL
	p.Namespace = req.Namespace
	p.RepoName = req.RepoName
	if req.Token != "" {
		p.Token = req.Token
	}
	if req.WebhookSecret != "" {
		p.WebhookSecret = req.WebhookSecret
	}
	p.TemplateID = req.TemplateID
	p.AIConfigID = req.AIConfigID
	p.CustomPrompt = req.CustomPrompt
	if req.Enabled != nil {
		p.Enabled = *req.Enabled
	}
	return p, s.projectRepo.Update(p)
}

func (s *ProjectService) Delete(id uint64) error {
	return s.projectRepo.Delete(id)
}

func (s *ProjectService) List(page repository.PageQuery, keyword string) ([]domain.Project, int64, error) {
	return s.projectRepo.List(page, keyword)
}

type CreateProjectReq struct {
	Name          string
	Platform      string
	CloneURL      string
	Namespace     string
	RepoName      string
	Token         string
	WebhookSecret string
	TemplateID    *uint64
	AIConfigID    *uint64
	CustomPrompt  string
	Enabled       *bool
}
