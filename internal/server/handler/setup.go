package handler

import (
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/ftpmanager/ftpmanager/internal/pkg/config"
	"github.com/ftpmanager/ftpmanager/internal/server/setup"
	"gopkg.in/yaml.v3"
)

func (h *Handler) SetupPage(c *gin.Context) {
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(200, setupPageHTML)
}

func (h *Handler) SetupTestConnection(c *gin.Context) {
	var req setup.SetupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "msg": "参数错误: " + err.Error(), "data": nil})
		return
	}
	if err := setup.TestConnection(req); err != nil {
		c.JSON(400, gin.H{"code": 400, "msg": "连接失败: " + err.Error(), "data": nil})
		return
	}
	c.JSON(200, gin.H{"code": 0, "msg": "success", "data": nil})
}

func (h *Handler) SetupComplete(c *gin.Context) {
	var req setup.SetupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "msg": "参数错误: " + err.Error(), "data": nil})
		return
	}
	if req.Port <= 0 {
		req.Port = 8021
	}

	res, err := setup.InitDatabase(req)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "msg": err.Error(), "data": nil})
		return
	}

	cfg := config.DefaultConfig()
	cfg.Database.DSN = res.DSN
	cfg.Server.Port = req.Port
	cfg.JWT.Secret = res.JWTSecret
	cfg.Encryption.Key = res.EncryptKey

	configPath := h.getConfigPath()
	if err := saveConfig(configPath, cfg); err != nil {
		c.JSON(500, gin.H{"code": 500, "msg": "保存配置失败: " + err.Error(), "data": nil})
		return
	}

	c.JSON(200, gin.H{
		"code": 0,
		"msg":  "success",
		"data": gin.H{
			"message": "配置已完成，请重启 FTP Manager 服务后访问",
		},
	})
}

func (h *Handler) getConfigPath() string {
	if h.configPath != "" {
		return h.configPath
	}
	wd, _ := os.Getwd()
	p := filepath.Join(wd, "config.yaml")
	if _, err := os.Stat(p); err == nil {
		return p
	}
	exe, _ := os.Executable()
	return filepath.Join(filepath.Dir(exe), "config.yaml")
}

func saveConfig(path string, cfg config.Config) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}
