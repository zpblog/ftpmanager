package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/ftpmanager/ftpmanager/internal/pkg/jwt"
)

func (h *Handler) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录", "data": nil})
			c.Abort()
			return
		}
		token := strings.TrimPrefix(auth, "Bearer ")
		claims, err := jwt.Parse(h.cfg.JWT.Secret, token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "登录已过期", "data": nil})
			c.Abort()
			return
		}
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)
		c.Next()
	}
}

func (h *Handler) requireSuperAdmin(c *gin.Context) bool {
	role, _ := c.Get("role")
	if role != "super_admin" {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "需要超级管理员权限", "data": nil})
		c.Abort()
		return false
	}
	return true
}
