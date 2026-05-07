package handler

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/ai-codereview/pro/internal/repository"
	"github.com/ai-codereview/pro/pkg/response"
)

type DashboardHandler struct {
	reviewRepo  *repository.ReviewRepo
	projectRepo *repository.ProjectRepo
}

func NewDashboardHandler(reviewRepo *repository.ReviewRepo, projectRepo *repository.ProjectRepo) *DashboardHandler {
	return &DashboardHandler{reviewRepo: reviewRepo, projectRepo: projectRepo}
}

// Overview returns global statistics.
// GET /api/v1/dashboard/overview
func (h *DashboardHandler) Overview(c *gin.Context) {
	stats, err := h.reviewRepo.OverviewStats()
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}

	// Total project count
	_, totalProjects, _ := h.projectRepo.List(repository.PageQuery{Page: 1, PageSize: 1}, "")

	// Severity distribution for last 30 days
	since := time.Now().AddDate(0, 0, -30)
	severityDist, _ := h.reviewRepo.SeverityDistribution(0, since)

	stats["total_projects"] = totalProjects
	stats["severity_distribution"] = severityDist

	response.Success(c, stats)
}

// Trend returns review count and avg score trend by day.
// GET /api/v1/dashboard/trend?days=30&project_id=1
func (h *DashboardHandler) Trend(c *gin.Context) {
	days := 30
	if v := c.Query("days"); v != "" {
		days = int(parseUint64(v))
		if days <= 0 || days > 365 {
			days = 30
		}
	}
	var projectID uint64
	if v := c.Query("project_id"); v != "" {
		projectID = parseUint64(v)
	}

	trend, err := h.reviewRepo.TrendByDay(projectID, days)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, trend)
}

// Members returns developer submission behavior analysis.
// GET /api/v1/dashboard/members?project_id=1&days=30
func (h *DashboardHandler) Members(c *gin.Context) {
	days := 30
	if v := c.Query("days"); v != "" {
		days = int(parseUint64(v))
		if days <= 0 || days > 365 {
			days = 30
		}
	}
	var projectID uint64
	if v := c.Query("project_id"); v != "" {
		projectID = parseUint64(v)
	}

	since := time.Now().AddDate(0, 0, -days)
	members, err := h.reviewRepo.MemberStats(projectID, since)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, members)
}
