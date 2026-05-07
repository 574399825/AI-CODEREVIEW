package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/ai-codereview/pro/internal/domain"
	"github.com/ai-codereview/pro/internal/repository"
	"github.com/ai-codereview/pro/pkg/response"
)

type ReportHandler struct {
	repo *repository.ReportConfigRepo
}

func NewReportHandler(repo *repository.ReportConfigRepo) *ReportHandler {
	return &ReportHandler{repo: repo}
}

func (h *ReportHandler) List(c *gin.Context) {
	page := pageQuery(c)
	configs, total, err := h.repo.List(page)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.SuccessPage(c, total, page.Page, page.PageSize, configs)
}

func (h *ReportHandler) Create(c *gin.Context) {
	var req reportConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	cfg := &domain.ReportConfig{
		ProjectID:  req.ProjectID,
		Name:       req.Name,
		ReportType: req.ReportType,
		CronExpr:   req.CronExpr,
		Recipients: req.Recipients,
		IsActive:   true,
	}
	if err := h.repo.Create(cfg); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, cfg)
}

func (h *ReportHandler) Update(c *gin.Context) {
	id := parseID(c)
	var req reportConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	cfg, err := h.repo.FindByID(id)
	if err != nil {
		response.NotFound(c, "report config not found")
		return
	}
	cfg.Name = req.Name
	cfg.ReportType = req.ReportType
	cfg.CronExpr = req.CronExpr
	cfg.Recipients = req.Recipients
	if req.IsActive != nil {
		cfg.IsActive = *req.IsActive
	}
	if err := h.repo.Update(cfg); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, cfg)
}

func (h *ReportHandler) Delete(c *gin.Context) {
	id := parseID(c)
	if err := h.repo.Delete(id); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, nil)
}

type reportConfigRequest struct {
	ProjectID  *uint64                `json:"project_id"`
	Name       string                 `json:"name" binding:"required"`
	ReportType string                 `json:"report_type" binding:"required,oneof=daily weekly monthly custom"`
	CronExpr   string                 `json:"cron_expr" binding:"required"`
	Recipients domain.JSONStringSlice `json:"recipients"`
	IsActive   *bool                  `json:"is_active"`
}

// SentinelHandler

type SentinelHandler struct {
	repo *repository.SentinelRepo
}

func NewSentinelHandler(repo *repository.SentinelRepo) *SentinelHandler {
	return &SentinelHandler{repo: repo}
}

func (h *SentinelHandler) List(c *gin.Context) {
	page := pageQuery(c)
	var projectID uint64
	if v := c.Query("project_id"); v != "" {
		projectID = parseUint64(v)
	}
	sentinels, total, err := h.repo.List(page, projectID)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.SuccessPage(c, total, page.Page, page.PageSize, sentinels)
}

func (h *SentinelHandler) Create(c *gin.Context) {
	var req sentinelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	s := &domain.Sentinel{
		ProjectID:     req.ProjectID,
		Name:          req.Name,
		Description:   req.Description,
		Metric:        req.Metric,
		Operator:      req.Operator,
		Threshold:     req.Threshold,
		TimeWindow:    req.TimeWindow,
		FrequencyCron: req.FrequencyCron,
		IMConfigIDs:   req.IMConfigIDs,
		IsActive:      true,
	}
	if err := h.repo.Create(s); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, s)
}

func (h *SentinelHandler) Update(c *gin.Context) {
	id := parseID(c)
	var req sentinelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	s, err := h.repo.FindByID(id)
	if err != nil {
		response.NotFound(c, "sentinel not found")
		return
	}
	s.Name = req.Name
	s.Description = req.Description
	s.Metric = req.Metric
	s.Operator = req.Operator
	s.Threshold = req.Threshold
	s.TimeWindow = req.TimeWindow
	s.FrequencyCron = req.FrequencyCron
	s.IMConfigIDs = req.IMConfigIDs
	if req.IsActive != nil {
		s.IsActive = *req.IsActive
	}
	if err := h.repo.Update(s); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, s)
}

func (h *SentinelHandler) Delete(c *gin.Context) {
	id := parseID(c)
	if err := h.repo.Delete(id); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, nil)
}

type sentinelRequest struct {
	ProjectID     uint64                  `json:"project_id" binding:"required"`
	Name          string                  `json:"name" binding:"required"`
	Description   string                  `json:"description"`
	Metric        string                  `json:"metric" binding:"required"`
	Operator      string                  `json:"operator" binding:"required,oneof=lt lte gt gte eq"`
	Threshold     float64                 `json:"threshold" binding:"required"`
	TimeWindow    int                     `json:"time_window" binding:"required"`
	FrequencyCron string                  `json:"frequency_cron" binding:"required"`
	IMConfigIDs   domain.JSONInt64Slice   `json:"im_config_ids"`
	IsActive      *bool                   `json:"is_active"`
}
