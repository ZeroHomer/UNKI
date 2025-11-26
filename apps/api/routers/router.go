package routers

import (
	"api/handlers"

	"github.com/gin-gonic/gin"
)

func InitRouter(r *gin.Engine) {
	// 健康检查
	r.GET("/health", handlers.Health)

	// API v1 版本路由
	v1 := r.Group("/api/v1")
	{
		// 用户相关路由
		v1.POST("/users/register", handlers.Register)
		v1.POST("/users/login", handlers.Login)
		v1.GET("/users/profile", handlers.GetProfile)
		v1.PUT("/users/profile", handlers.UpdateProfile)

		// 产品相关路由
		v1.GET("/products", handlers.GetProducts)
		v1.GET("/products/:id", handlers.GetProduct)
		v1.POST("/products", handlers.CreateProduct)
		v1.PUT("/products/:id", handlers.UpdateProduct)
		v1.DELETE("/products/:id", handlers.DeleteProduct)

		// 订单相关路由
		v1.GET("/orders", handlers.GetOrders)
		v1.GET("/orders/:id", handlers.GetOrder)
		v1.POST("/orders", handlers.CreateOrder)
		v1.PUT("/orders/:id", handlers.UpdateOrder)
		v1.DELETE("/orders/:id", handlers.DeleteOrder)
	}
}