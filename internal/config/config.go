package config

import (
	"fmt"

	"github.com/spf13/viper"
)

type Config struct {
	Port     string
	WsSecret string `mapstructure:"ws_secret"`
	Redis    RedisConfig
	Consul   ConsulConfig
	Gateway  GatewayConfig
}

type RedisConfig struct {
	Urls     []string
	Password string
}

type ConsulConfig struct {
	Url   string
	Token string
}

type GatewayConfig struct {
	ServiceName string `mapstructure:"service_name"`
}

func NewConfig(mode *string) (*Config, error) {
	vp := viper.New()
	vp.SetConfigName(*mode)
	vp.AddConfigPath(".")
	vp.SetConfigType("toml")

	if err := vp.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("讀取設定檔 [%s.toml] 失敗: %w", *mode, err)
	}

	var config Config
	if err := vp.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("解析設定檔失敗: %w", err)
	}

	return &config, nil
}
