package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/ai-codereview/pro/internal/repository"
	"github.com/ai-codereview/pro/internal/service"
	"github.com/ai-codereview/pro/pkg/response"
)

type ChangeEventHandler struct {
	repo      *repository.ChangeEventRepo
	reviewSvc *service.ReviewService
}

func NewChangeEventHandler(repo *repository.ChangeEventRepo, reviewSvc *service.ReviewService) *ChangeEventHandler {
	return &ChangeEventHandler{repo: repo, reviewSvc: reviewSvc}
}

// List 列出变更事件（支持按项目和状态过滤）
func (h *ChangeEventHandler) List(c *gin.Context) {
	page := pageQuery(c)
	q := repository.ChangeEventQuery{
		PageQuery: page,
		Status:    c.Query("status"),
	}
	if v := c.Query("project_id"); v != "" {
		q.ProjectID = parseUint64(v)
	}

	list, total, err := h.repo.List(q)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.SuccessPage(c, total, page.Page, page.PageSize, list)
}

// TriggerReview 把一条变更事件转为手动审查任务
func (h *ChangeEventHandler) TriggerReview(c *gin.Context) {
	id := parseID(c)
	event, err := h.repo.FindByID(id)
	if err != nil {
		response.NotFound(c, "change event not found")
		return
	}

	if err := h.reviewSvc.TriggerManualReview(
		event.ProjectID,
		event.CommitSHA,
		event.Branch,
		event.Author,
		event.AuthorEmail,
		event.EventType,
	); err != nil {
		response.ServerError(c, err.Error())
		return
	}

	// 更新状态为 reviewed
	_ = h.repo.UpdateStatus(id, "reviewed")

	response.Success(c, gin.H{"message": "review triggered"})
}

// Ignore 忽略一条变更事件
func (h *ChangeEventHandler) Ignore(c *gin.Context) {
	id := parseID(c)
	if _, err := h.repo.FindByID(id); err != nil {
		response.NotFound(c, "change event not found")
		return
	}
	_ = h.repo.UpdateStatus(id, "ignored")
	response.Success(c, gin.H{"message": "ignored"})
}
