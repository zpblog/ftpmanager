package server

import (
	"github.com/gin-gonic/gin"
	"github.com/ftpmanager/ftpmanager/internal/server/handler"
)

func SetupRoutes(r *gin.Engine, h *handler.Handler, setupMode bool) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	if setupMode {
		r.GET("/", h.SetupPage)
		r.GET("/setup", h.SetupPage)
		r.POST("/api/setup", h.SetupComplete)
		r.POST("/api/setup/test", h.SetupTestConnection)
		return
	}

	// 正常模式路由
	api := r.Group("/api/v1")
	api.POST("/auth/login", h.Login)

	// Agent 专用（API Key 认证，不能放在 AuthMiddleware 下，否则会要求 Bearer token 导致 401 未登录）
	agentGroup := r.Group("/api/v1/agent")
	agentGroup.Use(h.AgentAuthMiddleware())
	{
		agentGroup.GET("/config", h.AgentConfig)
		agentGroup.POST("/heartbeat", h.AgentHeartbeat)
	}

	// 需要 JWT 的管理接口
	api.Use(h.AuthMiddleware())
	{
		api.GET("/servers", h.ListServers)
		api.POST("/servers", h.CreateServer)
		api.PUT("/servers/:id", h.UpdateServer)
		api.DELETE("/servers/:id", h.DeleteServer)
		api.GET("/sites", h.ListSites)
		api.POST("/sites", h.CreateSite)
		api.PUT("/sites/:id", h.UpdateSite)
		api.DELETE("/sites/:id", h.DeleteSite)
		api.GET("/sites/:id/users", h.ListSiteUsers)
		api.GET("/users", h.ListUsers)
		api.POST("/users", h.CreateUser)
		api.PUT("/users/:id", h.UpdateUser)
		api.DELETE("/users/:id", h.DeleteUser)
		api.PUT("/users/:id/password", h.UpdateUserPassword)
		api.GET("/users/:id/sites", h.ListUserSites)
		api.POST("/users/:id/sites", h.AssignUserSites)
		api.DELETE("/users/:id/sites/:site_id", h.RemoveUserSite)
		api.GET("/dashboard", h.Dashboard)
	}

	// 静态页面与登录
	r.GET("/", func(c *gin.Context) { c.Redirect(302, "/app") })
	r.GET("/login", h.LoginPage)
	r.GET("/app", h.AppPage)
	r.Static("/assets", "./web/assets")
	r.Static("/prototype", "./prototype")
}
