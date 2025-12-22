package config

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Server Server
}

var GlobalConfigInstance *Config

type Server struct {
	Host string `envconfig:"SERVER_HOST"`
	Port int    `envconfig:"SERVER_PORT"`
}

func Load() (*Config, error) {
	cfg := Config{}
	err := envconfig.Process("", &cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to load env variable into config struct: %w", err)
	}
	GlobalConfigInstance = &cfg

	return &cfg, nil
}
