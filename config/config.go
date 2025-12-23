package config

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Server Server
}

type Server struct {
	Host string `envconfig:"HTTP_HOST" default:"localhost"`
	Port int    `envconfig:"HTTP_PORT" default:"8080"`
}

// var GlobalConfigInstance *Config

func LoadConfig() (Config, error) {
	cfg := Config{}
	err := envconfig.Process("", &cfg)
	
	if err != nil {
		return Config{}, fmt.Errorf("failed to load config from env: %w", err)
	}

	return cfg, nil
}


// func Load() (*Config, error) {
// 	cfg := Config{}
// 	err := envconfig.Process("", &cfg)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to load env variable into config struct: %w", err)
// 	}
// 	GlobalConfigInstance = &cfg

// 	return &cfg, nil
// }
