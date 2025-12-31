package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"edu-gateway/internal/cache"
	"edu-gateway/internal/config"
	"edu-gateway/internal/database"
	"edu-gateway/internal/router"
	"edu-gateway/internal/service"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig("")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化数据库
	if err := database.InitPostgres(&cfg.Database); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.ClosePostgres()
	log.Println("Database initialized successfully")

	// 初始化 Redis
	if err := cache.InitRedis(&cfg.Redis); err != nil {
		log.Fatalf("Failed to initialize redis: %v", err)
	}
	defer cache.CloseRedis()
	log.Println("Redis initialized successfully")

	// 初始化 go-micro 服务
	if err := service.InitMicroService(cfg); err != nil {
		log.Fatalf("Failed to initialize micro service: %v", err)
	}
	defer service.StopMicroService()
	log.Println("Micro service initialized successfully")

	// 创建 Gin 路由
	router := router.SetupRouter(cfg)

	// 创建 HTTP 服务器
	srv := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", cfg.Server.Address, cfg.Server.Port),
		Handler: router,
	}

	// 启动 HTTP 服务器（在 goroutine 中）
	go func() {
		log.Printf("Starting HTTP server on %s:%d", cfg.Server.Address, cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// 启动 go-micro 服务（在 goroutine 中）
	go func() {
		if err := service.StartMicroService(); err != nil {
			log.Fatalf("Failed to start micro service: %v", err)
		}
	}()

	// 等待中断信号以优雅地关闭服务器
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// 优雅关闭
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited")
}

