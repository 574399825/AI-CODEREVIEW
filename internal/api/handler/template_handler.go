package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/ai-codereview/pro/internal/domain"
	"github.com/ai-codereview/pro/internal/repository"
	"github.com/ai-codereview/pro/pkg/response"
)

type TemplateHandler struct {
	repo     *repository.TemplateRepo
	ruleRepo *repository.ReviewRuleRepo
}

func NewTemplateHandler(repo *repository.TemplateRepo, ruleRepo *repository.ReviewRuleRepo) *TemplateHandler {
	return &TemplateHandler{repo: repo, ruleRepo: ruleRepo}
}

func (h *TemplateHandler) List(c *gin.Context) {
	page := pageQuery(c)
	templates, total, err := h.repo.List(page)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.SuccessPage(c, total, page.Page, page.PageSize, templates)
}

func (h *TemplateHandler) Get(c *gin.Context) {
	id := parseID(c)
	t, err := h.repo.FindByID(id)
	if err != nil {
		response.NotFound(c, "template not found")
		return
	}
	response.Success(c, t)
}

func (h *TemplateHandler) Create(c *gin.Context) {
	var req templateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	t := &domain.ProjectTemplate{
		Name:           req.Name,
		Description:    req.Description,
		FileExtensions: req.FileExtensions,
		BasePrompt:     req.BasePrompt,
		ReviewStyle:    req.ReviewStyle,
	}
	if err := h.repo.Create(t); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, t)
}

func (h *TemplateHandler) Update(c *gin.Context) {
	id := parseID(c)
	var req templateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	t, err := h.repo.FindByID(id)
	if err != nil {
		response.NotFound(c, "template not found")
		return
	}
	t.Name = req.Name
	t.Description = req.Description
	t.FileExtensions = req.FileExtensions
	t.BasePrompt = req.BasePrompt
	t.ReviewStyle = req.ReviewStyle
	if err := h.repo.Update(t); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, t)
}

func (h *TemplateHandler) Delete(c *gin.Context) {
	id := parseID(c)
	if err := h.repo.Delete(id); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, nil)
}

// ─── Review Rule handlers ─────────────────────────────────────────────────────

func (h *TemplateHandler) ListRules(c *gin.Context) {
	templateID := parseID(c)
	rules, err := h.ruleRepo.ListByTemplateID(templateID)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, rules)
}

func (h *TemplateHandler) CreateRule(c *gin.Context) {
	templateID := parseID(c)
	var req ruleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	rule := &domain.ReviewRule{
		TemplateID:    templateID,
		Name:          req.Name,
		PathPattern:   req.PathPattern,
		FileExtension: req.FileExtension,
		InjectPrompt:  req.InjectPrompt,
		Priority:      req.Priority,
	}
	if err := h.ruleRepo.Create(rule); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, rule)
}

func (h *TemplateHandler) UpdateRule(c *gin.Context) {
	ruleID := parseRuleID(c)
	var req ruleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	rule, err := h.ruleRepo.FindByID(ruleID)
	if err != nil {
		response.NotFound(c, "rule not found")
		return
	}
	rule.Name = req.Name
	rule.PathPattern = req.PathPattern
	rule.FileExtension = req.FileExtension
	rule.InjectPrompt = req.InjectPrompt
	rule.Priority = req.Priority
	if err := h.ruleRepo.Update(rule); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, rule)
}

func (h *TemplateHandler) DeleteRule(c *gin.Context) {
	ruleID := parseRuleID(c)
	if err := h.ruleRepo.Delete(ruleID); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, nil)
}

func parseRuleID(c *gin.Context) uint64 {
	id, _ := strconv.ParseUint(c.Param("rule_id"), 10, 64)
	return id
}


type templateRequest struct {
	Name           string                   `json:"name" binding:"required"`
	Description    string                   `json:"description"`
	FileExtensions domain.JSONStringSlice   `json:"file_extensions"`
	BasePrompt     string                   `json:"base_prompt"`
	ReviewStyle    string                   `json:"review_style"`
}

type ruleRequest struct {
	Name          string `json:"name" binding:"required"`
	PathPattern   string `json:"path_pattern"`
	FileExtension string `json:"file_extension"`
	InjectPrompt  string `json:"inject_prompt" binding:"required"`
	Priority      int    `json:"priority"`
}
