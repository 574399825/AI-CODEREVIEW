package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/ai-codereview/pro/internal/repository"
	"github.com/ai-codereview/pro/internal/service"
	"github.com/ai-codereview/pro/pkg/response"
)

type ProjectHandler struct {
	svc *service.ProjectService
}

func NewProjectHandler(svc *service.ProjectService) *ProjectHandler {
	return &ProjectHandler{svc: svc}
}

func (h *ProjectHandler) List(c *gin.Context) {
	page := pageQuery(c)
	keyword := c.Query("keyword")
	projects, total, err := h.svc.List(page, keyword)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.SuccessPage(c, total, page.Page, page.PageSize, projects)
}

func (h *ProjectHandler) Get(c *gin.Context) {
	id := parseID(c)
	p, err := h.svc.GetByID(id)
	if err != nil {
		response.NotFound(c, "project not found")
		return
	}
	response.Success(c, p)
}

func (h *ProjectHandler) Create(c *gin.Context) {
	var req createProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	p, err := h.svc.Create(service.CreateProjectReq{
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
	})
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, p)
}

func (h *ProjectHandler) Update(c *gin.Context) {
	id := parseID(c)
	var req createProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	p, err := h.svc.Update(id, service.CreateProjectReq{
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
		Enabled:       req.Enabled,
	})
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, p)
}

func (h *ProjectHandler) Delete(c *gin.Context) {
	id := parseID(c)
	if err := h.svc.Delete(id); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, nil)
}

type createProjectRequest struct {
	Name          string  `json:"name" binding:"required"`
	Platform      string  `json:"platform" binding:"required,oneof=gitlab github gitee gitea"`
	CloneURL      string  `json:"clone_url" binding:"required"`
	Namespace     string  `json:"namespace" binding:"required"`
	RepoName      string  `json:"repo_name" binding:"required"`
	Token         string  `json:"token"`
	WebhookSecret string  `json:"webhook_secret"`
	TemplateID    *uint64 `json:"template_id"`
	AIConfigID    *uint64 `json:"ai_config_id"`
	CustomPrompt  string  `json:"custom_prompt"`
	Enabled       *bool   `json:"enabled"`
}

// ─── shared helpers ───────────────────────────────────────────────────────────

func pageQuery(c *gin.Context) repository.PageQuery {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	return repository.PageQuery{Page: page, PageSize: pageSize}
}

func parseID(c *gin.Context) uint64 {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	return id
}
