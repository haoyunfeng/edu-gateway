package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"edu-gateway/internal/cache"
	"edu-gateway/internal/database"
)

// HealthHandler 健康检查处理器
type HealthHandler struct{}

// NewHealthHandler 创建健康检查处理器
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// Check 健康检查
func (h *HealthHandler) Check(c *gin.Context) {
	status := gin.H{
		"status":  "ok",
		"service": "jidi-service",
	}

	// 检查数据库连接
	if database.DB != nil {
		if err := database.DB.Ping(); err != nil {
			status["database"] = "unhealthy"
			c.JSON(http.StatusServiceUnavailable, status)
			return
		}
		status["database"] = "healthy"
	}

	// 检查 Redis 连接
	if cache.RedisClient != nil {
		if err := cache.RedisClient.Ping(cache.GetContext()).Err(); err != nil {
			status["redis"] = "unhealthy"
			c.JSON(http.StatusServiceUnavailable, status)
			return
		}
		status["redis"] = "healthy"
	}

	c.JSON(http.StatusOK, status)
}

