package handler

import (
	"encoding/json"

	"github.com/gin-gonic/gin"
)

func (h *Handler) audit(c *gin.Context, action, targetType string, targetID int64, detail interface{}) {
	if h.db == nil {
		return
	}
	var userID interface{}
	if uid, ok := c.Get("user_id"); ok {
		userID = uid
	}
	var ip string
	if hdr := c.GetHeader("X-Forwarded-For"); hdr != "" {
		ip = hdr
	} else {
		ip = c.ClientIP()
	}
	var detailJSON interface{}
	if detail != nil {
		b, _ := json.Marshal(detail)
		detailJSON = string(b)
	}
	_, _ = h.db.Exec(
		`INSERT INTO audit_logs (user_id, action, target_type, target_id, detail, ip) VALUES (?,?,?,?,?,?)`,
		userID, action, targetType, targetID, detailJSON, ip,
	)
}
