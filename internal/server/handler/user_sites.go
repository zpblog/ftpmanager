package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func (h *Handler) ListUserSites(c *gin.Context) {
	userID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	rows, err := h.db.Query(`
		SELECT s.id, s.name, s.abbr, u.username 
		FROM user_sites us 
		JOIN sites s ON us.site_id = s.id 
		JOIN users u ON us.user_id = u.id 
		WHERE us.user_id = ?
	`, userID)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	defer rows.Close()

	var list []gin.H
	for rows.Next() {
		var siteID int64
		var siteName, abbr, username string
		rows.Scan(&siteID, &siteName, &abbr, &username)
		list = append(list, gin.H{
			"site_id":      siteID,
			"site_name":    siteName,
			"site_abbr":    abbr,
			"ftp_username": username + "_" + abbr,
		})
	}
	c.JSON(200, gin.H{"code": 0, "msg": "success", "data": gin.H{"list": list}})
}

func (h *Handler) AssignUserSites(c *gin.Context) {
	userID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req struct {
		SiteIDs []int64 `json:"site_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "msg": "参数错误", "data": nil})
		return
	}
	// 全量替换：先删除再插入
	h.db.Exec(`DELETE FROM user_sites WHERE user_id=?`, userID)
	for _, sid := range req.SiteIDs {
		h.db.Exec(`INSERT INTO user_sites (user_id, site_id) VALUES (?,?)`, userID, sid)
	}
	// 审计写入可读信息：用户名 + 站点列表
	var username, displayName string
	h.db.QueryRow(`SELECT username, COALESCE(display_name,'') FROM users WHERE id=?`, userID).Scan(&username, &displayName)
	var siteAbbrs []string
	if len(req.SiteIDs) > 0 {
		placeholders := ""
		args := make([]interface{}, 0, len(req.SiteIDs)+1)
		for i, sid := range req.SiteIDs {
			if i > 0 {
				placeholders += ","
			}
			placeholders += "?"
			args = append(args, sid)
		}
		rows, err := h.db.Query(`SELECT abbr FROM sites WHERE id IN (`+placeholders+`)`, args...)
		if err == nil && rows != nil {
			defer rows.Close()
			for rows.Next() {
				var abbr string
				rows.Scan(&abbr)
				siteAbbrs = append(siteAbbrs, abbr)
			}
		}
	}
	h.audit(c, "site_assign", "user", userID, gin.H{"username": username, "display_name": displayName, "site_abbrs": siteAbbrs})
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "success", "data": nil})
}

func (h *Handler) RemoveUserSite(c *gin.Context) {
	userID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	siteID, _ := strconv.ParseInt(c.Param("site_id"), 10, 64)
	var username, displayName, siteAbbr string
	h.db.QueryRow(`SELECT username, COALESCE(display_name,'') FROM users WHERE id=?`, userID).Scan(&username, &displayName)
	h.db.QueryRow(`SELECT abbr FROM sites WHERE id=?`, siteID).Scan(&siteAbbr)
	h.db.Exec(`DELETE FROM user_sites WHERE user_id=? AND site_id=?`, userID, siteID)
	h.audit(c, "site_unassign", "user", userID, gin.H{"username": username, "display_name": displayName, "site_abbr": siteAbbr})
	c.JSON(200, gin.H{"code": 0, "msg": "success", "data": nil})
}
