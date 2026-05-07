package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/ai-codereview/pro/internal/service"
	"github.com/ai-codereview/pro/pkg/response"
)

const (
	CtxUserID   = "user_id"
	CtxUsername = "username"
	CtxRoleID   = "role_id"
	CtxClaims   = "claims"
)

func JWT(authSvc *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			response.Unauthorized(c, "missing authorization header")
			c.Abort()
			return
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			response.Unauthorized(c, "invalid authorization header format")
			c.Abort()
			return
		}

		claims, err := authSvc.ValidateAccessToken(parts[1])
		if err != nil {
			response.Unauthorized(c, err.Error())
			c.Abort()
			return
		}

		c.Set(CtxUserID, claims.UserID)
		c.Set(CtxUsername, claims.Username)
		c.Set(CtxRoleID, claims.RoleID)
		c.Set(CtxClaims, claims)
		c.Next()
	}
}

func GetUserID(c *gin.Context) uint64 {
	v, _ := c.Get(CtxUserID)
	id, _ := v.(uint64)
	return id
}

func GetRoleID(c *gin.Context) uint64 {
	v, _ := c.Get(CtxRoleID)
	id, _ := v.(uint64)
	return id
}
