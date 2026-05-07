package handler

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/ai-codereview/pro/internal/repository"
	"github.com/ai-codereview/pro/internal/service"
	"github.com/ai-codereview/pro/pkg/response"
)

type ReviewHandler struct {
	reviewRepo *repository.ReviewRepo
	reviewSvc  *service.ReviewService
}

func NewReviewHandler(reviewRepo *repository.ReviewRepo, reviewSvc *service.ReviewService) *ReviewHandler {
	return &ReviewHandler{reviewRepo: reviewRepo, reviewSvc: reviewSvc}
}

func (h *ReviewHandler) List(c *gin.Context) {
	page := pageQuery(c)

	var projectID uint64
	if v := c.Query("project_id"); v != "" {
		projectID = parseUint64(v)
	}

	q := repository.ReviewListQuery{
		PageQuery: page,
		ProjectID: projectID,
		EventType: c.Query("event_type"),
		Author:    c.Query("author"),
		Status:    c.Query("status"),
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

	records, total, err := h.reviewRepo.List(q)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.SuccessPage(c, total, page.Page, page.PageSize, records)
}

func (h *ReviewHandler) Get(c *gin.Context) {
	id := parseID(c)
	record, err := h.reviewRepo.FindByID(id)
	if err != nil {
		response.NotFound(c, "review record not found")
		return
	}
	response.Success(c, record)
}

func (h *ReviewHandler) TriggerDeep(c *gin.Context) {
	id := parseID(c)
	if err := h.reviewSvc.TriggerDeepReview(c.Request.Context(), id); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, gin.H{"message": "deep review triggered"})
}

func (h *ReviewHandler) TriggerManual(c *gin.Context) {
	projectID := parseID(c)

	var req struct {
		CommitSHA   string `json:"commit_sha" binding:"required"`
		Branch      string `json:"branch" binding:"required"`
		Author      string `json:"author"`
		AuthorEmail string `json:"author_email"`
		EventType   string `json:"event_type"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if err := h.reviewSvc.TriggerManualReview(
		projectID, req.CommitSHA, req.Branch,
		req.Author, req.AuthorEmail, req.EventType,
	); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, gin.H{"message": "review triggered"})
}

func parseUint64(s string) uint64 {
	var v uint64
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return 0
		}
		v = v*10 + uint64(ch-'0')
	}
	return v
}
