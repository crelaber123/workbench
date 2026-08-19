package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	"workbench/server/dao"
	"workbench/server/internal/config"
	"workbench/server/model"
	"workbench/server/util/authutil"
	"workbench/server/util/errors"
	"workbench/server/util/response"
)

const (
	CtxUserID   = "userId"
	CtxUsername = "username"
	CtxUserRole = "userRole"
)

func CurrentUserID(c *gin.Context) int64 {
	v, _ := c.Get(CtxUserID)
	id, _ := v.(int64)
	return id
}

func CurrentUserRole(c *gin.Context) string {
	v, _ := c.Get(CtxUserRole)
	role, _ := v.(string)
	return role
}

func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Machine token (shell capture) → admin
		if cfg := config.Get(); cfg != nil && cfg.Auth.Token != "" {
			if c.GetHeader("X-Workbench-Token") == cfg.Auth.Token {
				u, err := dao.GetUserByUsername("admin")
				if err == nil && u.Status == model.UserStatusEnabled {
					c.Set(CtxUserID, u.ID)
					c.Set(CtxUsername, u.Username)
					c.Set(CtxUserRole, u.Role)
					c.Next()
					return
				}
			}
		}

		auth := c.GetHeader("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			response.Error(c, errors.CodeUnauthorized, "请先登录")
			c.Abort()
			return
		}
		claims, err := authutil.ParseToken(strings.TrimPrefix(auth, "Bearer "))
		if err != nil {
			response.Error(c, errors.CodeUnauthorized, "登录已失效，请重新登录")
			c.Abort()
			return
		}
		u, err := dao.GetUserByID(claims.UserID)
		if err != nil || u.Status != model.UserStatusEnabled {
			response.Error(c, errors.CodeUnauthorized, "账号不可用")
			c.Abort()
			return
		}
		c.Set(CtxUserID, u.ID)
		c.Set(CtxUsername, u.Username)
		c.Set(CtxUserRole, u.Role)
		c.Next()
	}
}

func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		if CurrentUserRole(c) != model.RoleAdmin {
			response.Error(c, errors.CodeForbidden, "需要管理员权限")
			c.Abort()
			return
		}
		c.Next()
	}
}
