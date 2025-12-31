package config

import (
	"bytes"
	"fmt"
	"os"
	"time"

	consulapi "github.com/hashicorp/consul/api"
	consulConfig "github.com/go-micro/plugins/v4/config/source/consul"
	"github.com/spf13/viper"
	"go-micro.dev/v4/config"
	"go-micro.dev/v4/config/reader"
	"go-micro.dev/v4/config/reader/json"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Consul   ConsulConfig   `mapstructure:"consul"`
	Database DatabaseConfig `mapstructure:"database"`
	Redis    RedisConfig    `mapstructure:"redis"`
	Log      LogConfig      `mapstructure:"log"`
}

type ServerConfig struct {
	Name    string `mapstructure:"name"`
	Address string `mapstructure:"address"`
	Port    int    `mapstructure:"port"`
	RpcPort int    `mapstructure:"rpc_port"`
	Mode    string `mapstructure:"mode"`
}

type ConsulConfig struct {
	Address    string            `mapstructure:"address"`
	Datacenter string            `mapstructure:"datacenter"`
	Service    ConsulServiceConfig `mapstructure:"service"`
}

type ConsulServiceConfig struct {
	Name    string   `mapstructure:"name"`
	Tags    []string `mapstructure:"tags"`
	HealthCheck ConsulHealthCheck `mapstructure:"health_check"`
}

type ConsulHealthCheck struct {
	Interval                        string `mapstructure:"interval"`
	Timeout                         string `mapstructure:"timeout"`
	DeregisterCriticalServiceAfter  string `mapstructure:"deregister_critical_service_after"`
}

type DatabaseConfig struct {
	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`
	User            string `mapstructure:"user"`
	Password        string `mapstructure:"password"`
	DBName          string `mapstructure:"dbname"`
	SSLMode         string `mapstructure:"sslmode"`
	MaxOpenConns    int    `mapstructure:"max_open_conns"`
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"`
}

type RedisConfig struct {
	Host         string `mapstructure:"host"`
	Port         int    `mapstructure:"port"`
	Password     string `mapstructure:"password"`
	DB           int    `mapstructure:"db"`
	PoolSize     int    `mapstructure:"pool_size"`
	MinIdleConns int    `mapstructure:"min_idle_conns"`
}

type LogConfig struct {
	Level    string `mapstructure:"level"`
	Format   string `mapstructure:"format"`
	Output   string `mapstructure:"output"`
	FilePath string `mapstructure:"file_path"`
}

var GlobalConfig *Config

// LoadConfig 从 Consul 或本地文件加载配置
func LoadConfig(configPath string) (*Config, error) {
	viper.SetConfigType("yaml")
	
	// 优先从 Consul 加载配置
	if consulAddr := os.Getenv("CONSUL_ADDRESS"); consulAddr != "" {
		return loadFromConsul(consulAddr)
	}
	
	// 从本地文件加载配置
	if configPath != "" {
		viper.SetConfigFile(configPath)
	} else {
		viper.SetConfigName("config")
		viper.AddConfigPath("./config")
		viper.AddConfigPath("../config")
		viper.AddConfigPath("../../config")
	}
	
	// 支持环境变量覆盖
	viper.AutomaticEnv()
	
	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}
	
	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}
	
	GlobalConfig = &config
	return &config, nil
}

// loadFromConsul 从 Consul 配置中心加载配置
func loadFromConsul(consulAddr string) (*Config, error) {
	// 使用 go-micro 的 consul config source
	consulSource := consulConfig.NewSource(
		consulConfig.WithAddress(consulAddr),
		consulConfig.WithPrefix("edu-gateway"),
		consulConfig.StripPrefix(true),
	)

	// 创建配置管理器
	cfg, err := config.NewConfig(
		config.WithSource(consulSource),
		config.WithReader(json.NewReader(reader.WithEncoder(&yamlEncoder{}))),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create config from consul: %w", err)
	}

	// 读取配置
	var configData Config
	if err := cfg.Get().Scan(&configData); err != nil {
		return nil, fmt.Errorf("failed to scan config from consul: %w", err)
	}

	GlobalConfig = &configData
	return &configData, nil
}

// yamlEncoder 用于将 YAML 格式的配置转换为结构体
type yamlEncoder struct{}

func (e *yamlEncoder) String() string {
	return "yaml"
}

func (e *yamlEncoder) Encode(v interface{}) ([]byte, error) {
	return nil, nil
}

func (e *yamlEncoder) Decode(data []byte, v interface{}) error {
	viper.SetConfigType("yaml")
	if err := viper.ReadConfig(bytes.NewReader(data)); err != nil {
		return err
	}
	return viper.Unmarshal(v)
}

// WatchConsulConfig 监听 Consul 配置变化
func WatchConsulConfig(consulAddr string, onChange func(*Config)) error {
	consulSource := consulConfig.NewSource(
		consulConfig.WithAddress(consulAddr),
		consulConfig.WithPrefix("edu-gateway"),
		consulConfig.StripPrefix(true),
	)

	cfg, err := config.NewConfig(
		config.WithSource(consulSource),
		config.WithReader(json.NewReader(reader.WithEncoder(&yamlEncoder{}))),
	)
	if err != nil {
		return fmt.Errorf("failed to create config watcher: %w", err)
	}

	// 监听配置变化
	watcher, err := cfg.Watch()
	if err != nil {
		return fmt.Errorf("failed to create config watcher: %w", err)
	}

	go func() {
		for {
			value, err := watcher.Next()
			if err != nil {
				fmt.Printf("Error watching config: %v\n", err)
				time.Sleep(5 * time.Second)
				continue
			}

			var newConfig Config
			if err := value.Scan(&newConfig); err != nil {
				fmt.Printf("Error scanning config: %v\n", err)
				continue
			}

			GlobalConfig = &newConfig
			if onChange != nil {
				onChange(&newConfig)
			}
		}
	}()

	return nil
}

// SetConsulConfig 设置 Consul 配置中心的配置
func SetConsulConfig(consulAddr, key, value string) error {
	client, err := consulapi.NewClient(&consulapi.Config{
		Address: consulAddr,
	})
	if err != nil {
		return fmt.Errorf("failed to create consul client: %w", err)
	}

	kv := client.KV()
	_, err = kv.Put(&consulapi.KVPair{
		Key:   fmt.Sprintf("edu-gateway/%s", key),
		Value: []byte(value),
	}, nil)

	return err
}

