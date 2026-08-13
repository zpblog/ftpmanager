package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) AppPage(c *gin.Context) {
	data, err := appHTML.ReadFile("static/app.html")
	if err != nil {
		c.String(http.StatusInternalServerError, "页面加载失败")
		return
	}
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.Data(http.StatusOK, "text/html; charset=utf-8", data)
}
