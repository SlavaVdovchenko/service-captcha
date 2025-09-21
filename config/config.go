package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	HTTPPort int    `mapstructure:"HTTP_PORT"`
	MinPort  int    `mapstructure:"MIN_PORT"`
	MaxPort  int    `mapstructure:"MAX_PORT"`
	WSPath   string `mapstructure:"WS_PATH"`
}

func Load() (*Config, error) {
	v := viper.New()
	v.SetConfigFile(".env")
	v.SetConfigType("env")
	_ = v.ReadInConfig()

	v.SetDefault("HTTP_PORT", 8080)
	v.SetDefault("MIN_PORT", 38000)
	v.SetDefault("MAX_PORT", 40000)
	v.SetDefault("WS_PATH", "/ws")

	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}
	if cfg.MinPort > cfg.MaxPort {
		return nil, fmt.Errorf("MIN_PORT must be <= MAX_PORT")
	}
	return &cfg, nil
}
