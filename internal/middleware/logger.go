package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	HeaderXRequestID = "X-Request-ID"
)

// RequestID 为每个请求生成唯一的 ID
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader(HeaderXRequestID)
		if requestID == "" {
			requestID = uuid.New().String()
		}

		c.Set(HeaderXRequestID, requestID)
		c.Writer.Header().Set(HeaderXRequestID, requestID)

		c.Next()
	}
}

// Logger 日志中间件
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		end := time.Now()
		latency := end.Sub(start)

		// 获取 Request ID
		requestID := c.GetString(HeaderXRequestID)

		if len(c.Errors) > 0 {
			// 这里可以集成更强大的日志库，如 zap
			for _, e := range c.Errors.Errors() {
				zap.S().Errorw("Request Error",
					"request_id", requestID,
					"error", e,
				)
			}
		} else {
			// 打印访问日志
			zap.S().Infow("Request",
				"request_id", requestID,
				"status", c.Writer.Status(),
				"method", c.Request.Method,
				"path", path,
				"query", query,
				"ip", c.ClientIP(),
				"user-agent", c.Request.UserAgent(),
				"latency", latency,
			)
		}
	}
}
