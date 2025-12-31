package service

import (
	"fmt"
	"log"
	"time"

	"edu-gateway/internal/config"

	consulReg "github.com/go-micro/plugins/v4/registry/consul"
	"go-micro.dev/v4"
	"go-micro.dev/v4/registry"
)

var MicroService micro.Service
var Registry registry.Registry

// InitMicroService 初始化 go-micro 服务
func InitMicroService(cfg *config.Config) error {
	// 初始化 Consul 注册中心
	reg := consulReg.NewRegistry(
		registry.Addrs(cfg.Consul.Address),
	)

	Registry = reg

	// 创建 micro 服务
	MicroService = micro.NewService(
		micro.Name(cfg.Server.Name),
		micro.Address(fmt.Sprintf("%s:%d", cfg.Server.Address, cfg.Server.RpcPort)),
		micro.Registry(reg),
		micro.RegisterTTL(time.Second*30),
		micro.RegisterInterval(time.Second*10),
	)

	// 初始化服务
	MicroService.Init()

	log.Printf("Micro service initialized: %s at %s:%d", cfg.Server.Name, cfg.Server.Address, cfg.Server.Port)
	return nil
}

// StartMicroService 启动 micro 服务
func StartMicroService() error {
	log.Println("Starting micro service...")
	if err := MicroService.Run(); err != nil {
		return fmt.Errorf("failed to run micro service: %w", err)
	}
	return nil
}

// StopMicroService 停止 micro 服务
func StopMicroService() error {
	log.Println("Stopping micro service...")
	return nil
}
