package handler

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func (h *Handler) ListSites(c *gin.Context) {
	serverID := c.Query("server_id")
	var rows *sql.Rows
	var err error
	if serverID != "" {
		rows, err = h.db.Query(`SELECT s.id, s.server_id, s.name, s.abbr, s.ftp_base_dir, s.created_at, COALESCE(r.name,'') 
			FROM sites s LEFT JOIN servers r ON s.server_id=r.id WHERE s.server_id=? ORDER BY s.id`, serverID)
	} else {
		rows, err = h.db.Query(`SELECT s.id, s.server_id, s.name, s.abbr, s.ftp_base_dir, s.created_at, COALESCE(r.name,'') 
			FROM sites s LEFT JOIN servers r ON s.server_id=r.id ORDER BY s.id`)
	}
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	defer rows.Close()

	var list []gin.H
	for rows.Next() {
		var id, sid int64
		var name, abbr, dir, sname, createdAt string
		rows.Scan(&id, &sid, &name, &abbr, &dir, &createdAt, &sname)
		list = append(list, gin.H{
			"id": id, "server_id": sid, "name": name, "abbr": abbr,
			"ftp_base_dir": dir, "server_name": sname, "created_at": createdAt,
		})
	}
	c.JSON(200, gin.H{"code": 0, "msg": "success", "data": gin.H{"list": list}})
}

func (h *Handler) CreateSite(c *gin.Context) {
	if !h.requireSuperAdmin(c) {
		return
	}
	var req struct {
		ServerID   int64  `json:"server_id" binding:"required"`
		Name       string `json:"name" binding:"required"`
		Abbr       string `json:"abbr" binding:"required"`
		FTPBaseDir string `json:"ftp_base_dir" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "msg": "参数错误", "data": nil})
		return
	}
	res, err := h.db.Exec(`INSERT INTO sites (server_id, name, abbr, ftp_base_dir) VALUES (?,?,?,?)`,
		req.ServerID, req.Name, req.Abbr, req.FTPBaseDir)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	id, _ := res.LastInsertId()
	h.audit(c, "site_create", "site", id, req.Name+" "+req.Abbr)
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "success", "data": gin.H{"id": id}})
}

func (h *Handler) UpdateSite(c *gin.Context) {
	if !h.requireSuperAdmin(c) {
		return
	}
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req struct {
		Name       string `json:"name"`
		Abbr       string `json:"abbr"`
		FTPBaseDir string `json:"ftp_base_dir"`
	}
	c.ShouldBindJSON(&req)
	if req.Name != "" {
		h.db.Exec(`UPDATE sites SET name=? WHERE id=?`, req.Name, id)
	}
	if req.Abbr != "" {
		h.db.Exec(`UPDATE sites SET abbr=? WHERE id=?`, req.Abbr, id)
	}
	if req.FTPBaseDir != "" {
		h.db.Exec(`UPDATE sites SET ftp_base_dir=? WHERE id=?`, req.FTPBaseDir, id)
	}
	c.JSON(200, gin.H{"code": 0, "msg": "success", "data": nil})
}

func (h *Handler) DeleteSite(c *gin.Context) {
	if !h.requireSuperAdmin(c) {
		return
	}
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	h.db.Exec(`DELETE FROM sites WHERE id=?`, id)
	h.audit(c, "site_delete", "site", id, "")
	c.JSON(200, gin.H{"code": 0, "msg": "success", "data": nil})
}
