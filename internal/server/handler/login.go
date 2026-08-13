package handler

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ftpmanager/ftpmanager/internal/pkg/crypto"
	"github.com/ftpmanager/ftpmanager/internal/pkg/jwt"
)

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "msg": "参数错误", "data": nil})
		return
	}

	var id int64
	var username, hash, role, displayName string
	err := h.db.QueryRow(
		`SELECT id, username, password_hash, role, COALESCE(display_name, '') FROM users WHERE username = ?`,
		req.Username,
	).Scan(&id, &username, &hash, &role, &displayName)
	if err == sql.ErrNoRows || !crypto.ComparePassword(hash, req.Password) {
		c.JSON(401, gin.H{"code": 401, "msg": "用户名或密码错误", "data": nil})
		return
	}
	if role == "user" {
		c.JSON(401, gin.H{"code": 401, "msg": "普通用户无权限登录管理平台，仅超级管理员和管理员可登录", "data": nil})
		return
	}
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "msg": "服务器错误", "data": nil})
		return
	}

	token, exp, err := jwt.Generate(h.cfg.JWT.Secret, id, username, role, h.cfg.JWT.ExpireHours)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "msg": "生成令牌失败", "data": nil})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "success",
		"data": gin.H{
			"token":     token,
			"expires_at": exp.Format("2006-01-02T15:04:05Z07:00"),
			"user": gin.H{
				"id":           id,
				"username":     username,
				"role":         role,
				"display_name": displayName,
			},
		},
	})
}
