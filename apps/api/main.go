package main

import (
	"log"
	"net/http"

	"api/config"
	"api/routers"

	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化配置
	config.InitConfig()

	// 设置运行模式
	if config.AppConfig.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 创建路由引擎
	r := gin.Default()

	// 全局中间件
	r.Use(config.LoggerToFile())
	r.Use(config.Cors())
	r.Use(config.Exception())

	// 注册路由
	routers.InitRouter(r)

	// 启动服务器
	log.Printf("Server is running on port %s", config.AppConfig.Port)
	if err := r.Run(":" + config.AppConfig.Port); err != nil {
		log.Fatal("Server startup failed:", err)
	}
}