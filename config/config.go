package config

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Server Server
	Kafka  Kafka
}

type Server struct {
	Port int `envconfig:"HTTP_PORT" default:"8080"`
}

type Kafka struct {
	Host string `envconfig:"KAFKA_HOST"`
	Port int    `envconfig:"KAFKA_PORT"`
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
