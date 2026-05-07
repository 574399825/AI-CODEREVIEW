package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/ai-codereview/pro/internal/domain"
	"github.com/ai-codereview/pro/internal/repository"
	"github.com/ai-codereview/pro/pkg/response"
)

// RBAC checks if the current user's role has permission to access the current route.
func RBAC(roleRepo *repository.RoleRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleID := GetRoleID(c)
		if roleID == 0 {
			// no role — deny
			response.Forbidden(c, "access denied: no role assigned")
			c.Abort()
			return
		}

		role, err := roleRepo.FindByID(roleID)
		if err != nil {
			response.Forbidden(c, "access denied: role not found")
			c.Abort()
			return
		}

		if allowed(role, c.Request.Method, c.FullPath()) {
			c.Next()
			return
		}
		response.Forbidden(c, "access denied")
		c.Abort()
	}
}

func allowed(role *domain.Role, method, path string) bool {
	for _, perm := range role.APIPermissions {
		if matchMethod(perm.Method, method) && matchPath(perm.Path, path) {
			return true
		}
	}
	return false
}

func matchMethod(pattern, method string) bool {
	return pattern == "*" || strings.EqualFold(pattern, method)
}

func matchPath(pattern, path string) bool {
	if pattern == "/api/v1/*" || pattern == "*" {
		return true
	}
	if pattern == path {
		return true
	}
	// prefix wildcard: /api/v1/users/*
	if strings.HasSuffix(pattern, "/*") {
		prefix := strings.TrimSuffix(pattern, "/*")
		return strings.HasPrefix(path, prefix)
	}
	return false
}
