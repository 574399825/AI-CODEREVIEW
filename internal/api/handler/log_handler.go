package handler

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/ai-codereview/pro/internal/repository"
	"github.com/ai-codereview/pro/internal/service"
	"github.com/ai-codereview/pro/pkg/response"
)

type LogHandler struct {
	logSvc *service.LogService
}

func NewLogHandler(logSvc *service.LogService) *LogHandler {
	return &LogHandler{logSvc: logSvc}
}

// List queries system logs with filtering.
// GET /api/v1/logs?level=error&module=review&keyword=failed&start_time=...&end_time=...
func (h *LogHandler) List(c *gin.Context) {
	page := pageQuery(c)
	q := repository.LogListQuery{
		PageQuery: page,
		Level:     c.Query("level"),
		Module:    c.Query("module"),
		Keyword:   c.Query("keyword"),
	}

	if s := c.Query("start_time"); s != "" {
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			q.StartTime = &t
		}
	}
	if s := c.Query("end_time"); s != "" {
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			q.EndTime = &t
		}
	}

	logs, total, err := h.logSvc.List(q)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.SuccessPage(c, total, page.Page, page.PageSize, logs)
}
