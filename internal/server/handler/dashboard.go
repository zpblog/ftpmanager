package handler

import (
	"github.com/gin-gonic/gin"
)

func (h *Handler) Dashboard(c *gin.Context) {
	var siteCount, serverCount, userCount int
	var agentOnline int
	h.db.QueryRow(`SELECT COUNT(*) FROM sites`).Scan(&siteCount)
	h.db.QueryRow(`SELECT COUNT(*) FROM servers`).Scan(&serverCount)
	h.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&userCount)
	h.db.QueryRow(`SELECT COUNT(*) FROM servers WHERE last_heartbeat_at > DATE_SUB(NOW(), INTERVAL 10 MINUTE)`).Scan(&agentOnline)

	var recent []gin.H
	rows, _ := h.db.Query(`
		SELECT a.id, a.action, a.target_type, a.target_id, a.detail, a.created_at, COALESCE(u.username,'系统') 
		FROM audit_logs a LEFT JOIN users u ON a.user_id = u.id 
		ORDER BY a.created_at DESC LIMIT 10
	`)
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var id, tid int64
			var action, ttype, detail, createdAt, opUser string
			rows.Scan(&id, &action, &ttype, &tid, &detail, &createdAt, &opUser)
			recent = append(recent, gin.H{"action": action, "target_type": ttype, "target_id": tid, "detail": detail, "created_at": createdAt, "operator": opUser})
		}
	}

	c.JSON(200, gin.H{
		"code": 0, "msg": "success",
		"data": gin.H{
			"site_count":    siteCount,
			"server_count":  serverCount,
			"user_count":    userCount,
			"agent_online":  agentOnline,
			"recent_activity": recent,
		},
	})
}
