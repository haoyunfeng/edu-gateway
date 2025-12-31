package cache

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
	"edu-gateway/internal/config"
)

var RedisClient *redis.Client
var ctx = context.Background()

// InitRedis 初始化 Redis 连接
func InitRedis(cfg *config.RedisConfig) error {
	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	log.Printf("Connecting to Redis at %s (DB: %d)", addr, cfg.DB)
	
	RedisClient = redis.NewClient(&redis.Options{
		Addr:            addr,
		Password:        cfg.Password,
		DB:              cfg.DB,
		PoolSize:        cfg.PoolSize,
		MinIdleConns:    cfg.MinIdleConns,
		DialTimeout:     5 * time.Second,  // 连接超时
		ReadTimeout:     3 * time.Second,  // 读取超时
		WriteTimeout:    3 * time.Second,  // 写入超时
		PoolTimeout:     4 * time.Second,  // 连接池超时
		ConnMaxIdleTime: 5 * time.Minute,  // 连接最大空闲时间
		ConnMaxLifetime: 30 * time.Minute, // 连接最大生存时间
	})

	// 测试连接，带重试机制
	var err error
	maxRetries := 3
	for i := 0; i < maxRetries; i++ {
		log.Printf("Attempting to connect to Redis (attempt %d/%d)...", i+1, maxRetries)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_, err = RedisClient.Ping(ctx).Result()
		cancel()
		
		if err == nil {
			log.Printf("Successfully connected to Redis at %s", addr)
			return nil
		}
		
		log.Printf("Redis connection attempt %d failed: %v", i+1, err)
		if i < maxRetries-1 {
			waitTime := time.Duration(i+1) * time.Second
			log.Printf("Retrying in %v...", waitTime)
			time.Sleep(waitTime)
		}
	}

	return fmt.Errorf("failed to connect to redis at %s after %d retries: %w", addr, maxRetries, err)
}

// CloseRedis 关闭 Redis 连接
func CloseRedis() error {
	if RedisClient != nil {
		return RedisClient.Close()
	}
	return nil
}

// GetContext 获取 Redis 上下文
func GetContext() context.Context {
	return ctx
}

