package handler

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/ftpmanager/ftpmanager/internal/pkg/crypto"
)

func (h *Handler) ListUsers(c *gin.Context) {
	role := c.Query("role")
	var rows *sql.Rows
	var err error
	if role != "" {
		rows, err = h.db.Query(`SELECT id, username, role, COALESCE(display_name,''), created_at FROM users WHERE role=? ORDER BY id`, role)
	} else {
		rows, err = h.db.Query(`SELECT id, username, role, COALESCE(display_name,''), created_at FROM users ORDER BY id`)
	}
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	defer rows.Close()

	var list []gin.H
	for rows.Next() {
		var id int64
		var username, role, displayName, createdAt string
		rows.Scan(&id, &username, &role, &displayName, &createdAt)
		var count int
		h.db.QueryRow(`SELECT COUNT(*) FROM user_sites WHERE user_id=?`, id).Scan(&count)
		list = append(list, gin.H{
			"id": id, "username": username, "role": role, "display_name": displayName,
			"created_at": createdAt, "site_count": count,
		})
	}
	c.JSON(200, gin.H{"code": 0, "msg": "success", "data": gin.H{"list": list}})
}

func (h *Handler) CreateUser(c *gin.Context) {
	var req struct {
		Username    string `json:"username" binding:"required"`
		Password    string `json:"password" binding:"required,min=6"`
		Role        string `json:"role"`
		DisplayName string `json:"display_name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "msg": "参数错误", "data": nil})
		return
	}
	if req.Role == "" {
		req.Role = "user"
	}
	if req.Role == "admin" || req.Role == "super_admin" {
		if !h.requireSuperAdmin(c) {
			return
		}
	}
	// 用户名唯一性检查
	var exist int
	if err := h.db.QueryRow(`SELECT 1 FROM users WHERE username=?`, req.Username).Scan(&exist); err == nil {
		c.JSON(400, gin.H{"code": 400, "msg": "用户名已存在", "data": nil})
		return
	}
	passHash, _ := crypto.HashPassword(req.Password)
	passSync, _ := crypto.EncryptPassword(req.Password, h.cfg.Encryption.Key)
	res, err := h.db.Exec(`INSERT INTO users (username, password_hash, password_sync, role, display_name) VALUES (?,?,?,?,?)`,
		req.Username, passHash, passSync, req.Role, req.DisplayName)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") || strings.Contains(err.Error(), "1062") {
			c.JSON(400, gin.H{"code": 400, "msg": "用户名已存在", "data": nil})
			return
		}
		c.JSON(500, gin.H{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	id, _ := res.LastInsertId()
	h.audit(c, "user_create", "user", id, req.Username)
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "success", "data": gin.H{"id": id}})
}

func (h *Handler) UpdateUser(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req struct {
		Role        string `json:"role"`
		DisplayName string `json:"display_name"`
	}
	c.ShouldBindJSON(&req)
	if req.Role != "" {
		h.db.Exec(`UPDATE users SET role=? WHERE id=?`, req.Role, id)
	}
	h.db.Exec(`UPDATE users SET display_name=? WHERE id=?`, req.DisplayName, id)
	c.JSON(200, gin.H{"code": 0, "msg": "success", "data": nil})
}

func (h *Handler) DeleteUser(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	h.db.Exec(`DELETE FROM users WHERE id=?`, id)
	h.audit(c, "user_delete", "user", id, "")
	c.JSON(200, gin.H{"code": 0, "msg": "success", "data": nil})
}

func (h *Handler) UpdateUserPassword(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req struct {
		Password string `json:"password" binding:"required,min=6"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "msg": "参数错误", "data": nil})
		return
	}
	passHash, _ := crypto.HashPassword(req.Password)
	passSync, _ := crypto.EncryptPassword(req.Password, h.cfg.Encryption.Key)
	_, err := h.db.Exec(`UPDATE users SET password_hash=?, password_sync=? WHERE id=?`, passHash, passSync, id)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	c.JSON(200, gin.H{"code": 0, "msg": "success", "data": nil})
}
