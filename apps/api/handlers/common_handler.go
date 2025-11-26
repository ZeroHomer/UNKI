package handlers

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

// Health 健康检查
func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "服务正常",
		"data": gin.H{
			"status": "ok",
			"version": "1.0.0",
		},
	})
}