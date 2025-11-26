package main

import (
	"log"
	"net/http"
	"os"
	"github.com/gin-gonic/gin"
	"github.com/unki/backend/config"
	"github.com/unki/backend/api"
	"github.com/unki/backend/utils"
)

func main() {
	// 检查命令行参数
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "migrate":
			// 初始化配置
			config.Init()
			
			// 执行数据库迁移
			utils.InitDatabase()
			log.Println("数据库迁移完成")
			return
		default:
			log.Printf("未知命令: %s", os.Args[1])
			log.Println("可用命令: migrate")
			return
		}
	}

	// 初始化配置
	config.Init()

	// 初始化数据库
	utils.InitDatabase()

	// 创建 Gin 引擎
	r := gin.Default()

	// CORS 中间件
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusOK)
			return
		}
		c.Next()
	})

	// API 路由
	v1 := r.Group("/api/v1")
	{
		// 用户相关路由
		v1.POST("/users/register", api.Register)
		v1.POST("/users/login", api.Login)
		v1.GET("/users/profile", api.AuthMiddleware(), api.GetProfile)

		// 卡片相关路由
		v1.GET("/cards", api.AuthMiddleware(), api.GetCards)
		v1.POST("/cards", api.AuthMiddleware(), api.CreateCard)
		v1.PUT("/cards/:id", api.AuthMiddleware(), api.UpdateCard)
		v1.DELETE("/cards/:id", api.AuthMiddleware(), api.DeleteCard)

		// 复习相关路由
		v1.GET("/review", api.AuthMiddleware(), api.GetReviewCards)
		v1.POST("/review/:id", api.AuthMiddleware(), api.ReviewCard)
		v1.GET("/review/stats", api.AuthMiddleware(), api.GetReviewStats)

		// 统计相关路由
		v1.GET("/stats", api.AuthMiddleware(), api.GetUserStats)
	}

	// 启动服务器
	port := config.C.Server.Port
	if port == "" {
		port = "8080"
	}
	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}