package handler

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ftpmanager/ftpmanager/internal/pkg/crypto"
)

func (h *Handler) AgentAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := strings.TrimSpace(c.GetHeader("X-API-Key"))
		if apiKey == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "缺少 API Key，请在 Agent config.yaml 中配置 server.api_key", "data": nil})
			c.Abort()
			return
		}
		var serverID int64
		var serverName string
		err := h.db.QueryRow(`SELECT id, name FROM servers WHERE api_key=?`, apiKey).Scan(&serverID, &serverName)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "无效的 API Key：请确认 config.yaml 中 server.api_key 与平台创建的服务器 API Key 完全一致（注意首尾空格、复制完整）", "data": nil})
			c.Abort()
			return
		}
		c.Set("agent_server_id", serverID)
		c.Set("agent_server_name", serverName)
		c.Next()
	}
}

func (h *Handler) AgentConfig(c *gin.Context) {
	v, _ := c.Get("agent_server_id")
	serverID := v.(int64)

	rows, err := h.db.Query(`
		SELECT s.id, s.abbr, s.ftp_base_dir 
		FROM sites s 
		WHERE s.server_id = ?
	`, serverID)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	defer rows.Close()

	type siteUser struct {
		FTPUsername string `json:"ftp_username"`
		Password    string `json:"password"`
		UID         string `json:"uid"`
		GID         string `json:"gid"`
	}

	type siteInfo struct {
		SiteID     int64       `json:"site_id"`
		Abbr       string      `json:"abbr"`
		FTPBaseDir string      `json:"ftp_base_dir"`
		Users      []siteUser  `json:"users"`
	}

	var sites []siteInfo
	for rows.Next() {
		var siteID int64
		var abbr, ftpBaseDir string
		rows.Scan(&siteID, &abbr, &ftpBaseDir)

		// 获取该站点下已分配的用户
		urows, _ := h.db.Query(`
			SELECT u.username, u.password_sync 
			FROM user_sites us 
			JOIN users u ON us.user_id = u.id 
			WHERE us.site_id = ?
		`, siteID)
		var users []siteUser
		for urows.Next() {
			var username string
			var passSync []byte
			urows.Scan(&username, &passSync)
			password, err := crypto.DecryptPassword(passSync, h.cfg.Encryption.Key)
			if err != nil {
				c.JSON(500, gin.H{"code": 500, "msg": "用户 " + username + " 密码解密失败，请检查服务端 config 中 encryption.key 是否与初始化/创建用户时一致", "data": nil})
				return
			}
			// 不传 uid/gid，由 Agent 根据本地 ftp_system_user/ftp_system_group 配置
			users = append(users, siteUser{
				FTPUsername: username + "_" + abbr,
				Password:    password,
				UID:         "",
				GID:         "",
			})
		}
		urows.Close()

		sites = append(sites, siteInfo{
			SiteID:     siteID,
			Abbr:       abbr,
			FTPBaseDir: ftpBaseDir,
			Users:      users,
		})
	}

	c.JSON(200, gin.H{
		"code": 0, "msg": "success",
		"data": gin.H{
			"server_id": serverID,
			"sites":     sites,
		},
	})
}

func (h *Handler) AgentHeartbeat(c *gin.Context) {
	v, _ := c.Get("agent_server_id")
	serverID := v.(int64)
	var req struct {
		SyncStatus string `json:"sync_status"`
		SyncAt     string `json:"sync_at"`
		SyncedUsers int   `json:"synced_users"`
	}
	c.ShouldBindJSON(&req)

	now := time.Now().Format("2006-01-02 15:04:05")
	h.db.Exec(`UPDATE servers SET last_heartbeat_at=? WHERE id=?`, now, serverID)
	h.db.Exec(`INSERT INTO agent_heartbeats (server_id, reported_at, sync_status, sync_at) VALUES (?,?,?,?)`,
		serverID, now, req.SyncStatus, req.SyncAt)

	c.JSON(200, gin.H{
		"code": 0, "msg": "success",
		"data": gin.H{"next_sync_interval": 300},
	})
}
