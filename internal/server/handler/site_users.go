package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// ListSiteUsers 获取站点下已分配的用户列表（站点维度）
func (h *Handler) ListSiteUsers(c *gin.Context) {
	siteID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	rows, err := h.db.Query(`
		SELECT u.id, u.username, COALESCE(u.display_name,'') 
		FROM user_sites us 
		JOIN users u ON us.user_id = u.id 
		WHERE us.site_id = ?
	`, siteID)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	defer rows.Close()

	var list []gin.H
	for rows.Next() {
		var id int64
		var username, displayName string
		rows.Scan(&id, &username, &displayName)
		showName := displayName
		if showName == "" {
			showName = username
		}
		list = append(list, gin.H{
			"id":           id,
			"username":     username,
			"display_name": showName,
		})
	}
	c.JSON(200, gin.H{"code": 0, "msg": "success", "data": gin.H{"list": list}})
}
