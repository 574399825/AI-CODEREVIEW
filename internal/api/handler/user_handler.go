package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/ai-codereview/pro/internal/domain"
	"github.com/ai-codereview/pro/internal/repository"
	"github.com/ai-codereview/pro/internal/service"
	"github.com/ai-codereview/pro/pkg/response"
)

type UserHandler struct {
	svc *service.UserService
}

func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

func (h *UserHandler) List(c *gin.Context) {
	page := pageQuery(c)
	keyword := c.Query("keyword")
	users, total, err := h.svc.List(page, keyword)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.SuccessPage(c, total, page.Page, page.PageSize, users)
}

func (h *UserHandler) Create(c *gin.Context) {
	var req createUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	user, err := h.svc.Create(req.Username, req.Email, req.Password, req.RoleID)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, user)
}

func (h *UserHandler) Update(c *gin.Context) {
	id := parseID(c)
	var req updateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	user, err := h.svc.Update(id, service.UpdateUserReq{
		Email:    req.Email,
		Password: req.Password,
		RoleID:   req.RoleID,
		IsActive: req.IsActive,
	})
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, user)
}

func (h *UserHandler) Delete(c *gin.Context) {
	id := parseID(c)
	if err := h.svc.Delete(id); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, nil)
}

type createUserRequest struct {
	Username string  `json:"username" binding:"required"`
	Email    string  `json:"email" binding:"required,email"`
	Password string  `json:"password" binding:"required,min=6"`
	RoleID   *uint64 `json:"role_id"`
}

type updateUserRequest struct {
	Email    string  `json:"email"`
	Password string  `json:"password"`
	RoleID   *uint64 `json:"role_id"`
	IsActive *bool   `json:"is_active"`
}

// RoleHandler

type RoleHandler struct {
	repo *repository.RoleRepo
}

func NewRoleHandler(repo *repository.RoleRepo) *RoleHandler {
	return &RoleHandler{repo: repo}
}

func (h *RoleHandler) List(c *gin.Context) {
	roles, err := h.repo.List()
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, roles)
}

func (h *RoleHandler) Create(c *gin.Context) {
	var req roleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	role := buildRole(req)
	if err := h.repo.Create(role); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, role)
}

func (h *RoleHandler) Update(c *gin.Context) {
	id := parseID(c)
	var req roleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	role, err := h.repo.FindByID(id)
	if err != nil {
		response.NotFound(c, "role not found")
		return
	}
	role.Name = req.Name
	role.Description = req.Description
	role.MenuPermissions = req.MenuPermissions
	role.APIPermissions = req.APIPermissions
	if err := h.repo.Update(role); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, role)
}

func buildRole(req roleRequest) *domain.Role {
	return &domain.Role{
		Name:            req.Name,
		Description:     req.Description,
		MenuPermissions: req.MenuPermissions,
		APIPermissions:  req.APIPermissions,
	}
}

type roleRequest struct {
	Name            string                    `json:"name" binding:"required"`
	Description     string                    `json:"description"`
	MenuPermissions domain.JSONStringSlice    `json:"menu_permissions"`
	APIPermissions  domain.JSONAPIPermissions `json:"api_permissions"`
}
