package handler

import (
	"crypto/rand"
	"encoding/hex"
	"strconv"

	"github.com/gin-gonic/gin"
)

func (h *Handler) ListServers(c *gin.Context) {
	rows, err := h.db.Query(`SELECT id, name, host, api_key, last_heartbeat_at, created_at FROM servers ORDER BY id`)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	defer rows.Close()

	var list []gin.H
	for rows.Next() {
		var id int64
		var name, host, apiKey string
		var lastHeartbeat interface{}
		var createdAt string
		if err := rows.Scan(&id, &name, &host, &apiKey, &lastHeartbeat, &createdAt); err != nil {
			continue
		}
		list = append(list, gin.H{
			"id":                 id,
			"name":               name,
			"host":               host,
			"api_key":            apiKey,
			"last_heartbeat_at":  lastHeartbeat,
			"created_at":         createdAt,
		})
	}
	c.JSON(200, gin.H{"code": 0, "msg": "success", "data": gin.H{"list": list, "total": len(list)}})
}

func (h *Handler) CreateServer(c *gin.Context) {
	if !h.requireSuperAdmin(c) {
		return
	}
	var req struct {
		Name string `json:"name" binding:"required"`
		Host string `json:"host" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "msg": "参数错误", "data": nil})
		return
	}
	apiKey := "sk_" + randomHex(32)
	res, err := h.db.Exec(`INSERT INTO servers (name, host, api_key) VALUES (?, ?, ?)`, req.Name, req.Host, apiKey)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	id, _ := res.LastInsertId()
	h.audit(c, "server_create", "server", id, req.Name)
	c.JSON(200, gin.H{
		"code": 0, "msg": "success",
		"data": gin.H{"id": id, "name": req.Name, "host": req.Host, "api_key": apiKey},
	})
}

func (h *Handler) UpdateServer(c *gin.Context) {
	if !h.requireSuperAdmin(c) {
		return
	}
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req struct {
		Name string `json:"name"`
		Host string `json:"host"`
	}
	c.ShouldBindJSON(&req)
	if req.Name != "" {
		h.db.Exec(`UPDATE servers SET name=? WHERE id=?`, req.Name, id)
	}
	if req.Host != "" {
		h.db.Exec(`UPDATE servers SET host=? WHERE id=?`, req.Host, id)
	}
	c.JSON(200, gin.H{"code": 0, "msg": "success", "data": nil})
}

func (h *Handler) DeleteServer(c *gin.Context) {
	if !h.requireSuperAdmin(c) {
		return
	}
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	_, err := h.db.Exec(`DELETE FROM servers WHERE id=? AND NOT EXISTS (SELECT 1 FROM sites WHERE server_id=?)`, id, id)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	h.audit(c, "server_delete", "server", id, "")
	c.JSON(200, gin.H{"code": 0, "msg": "success", "data": nil})
}

func randomHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}
