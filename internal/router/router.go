package router

import (
	"edu-gateway/internal/config"
	"edu-gateway/internal/handler"
	"edu-gateway/internal/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRouter 设置所有路由
func SetupRouter(cfg *config.Config) *gin.Engine {
	// 设置 Gin 模式
	gin.SetMode(cfg.Server.Mode)

	router := gin.Default()

	// 健康检查
	healthHandler := handler.NewHealthHandler()
	router.GET("/health", healthHandler.Check)

	// API v1 路由组
	v1 := router.Group("/api/v1")
	{
		// 认证路由
		authHandler := handler.NewAuthHandler()
		v1.POST("/login", authHandler.Login)

		// 示例路由
		v1.GET("/ping", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "pong",
			})
		})

		// 课程类型路由（受保护）
		courseTypeHandler := handler.NewCourseTypeHandler()
		courseTypes := v1.Group("/course-types")
		courseTypes.Use(middleware.Auth()) // 启用 JWT 认证
		{
			courseTypes.POST("", courseTypeHandler.Create)
			courseTypes.GET("", courseTypeHandler.List)
			courseTypes.GET("/:id", courseTypeHandler.Get)
			courseTypes.PUT("/:id", courseTypeHandler.Update)
		}
	}

	return router
}
