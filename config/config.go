package config

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Server   Server
	Kafka    Kafka
	Postgres Postgres
}

type Server struct {
	Port int `envconfig:"HTTP_PORT" default:"8080"`
}

type Kafka struct {
	Host string `envconfig:"KAFKA_HOST"`
	Port int    `envconfig:"KAFKA_PORT"`
}

type Postgres struct {
	Host              string `envconfig:"POSTGRES_HOST"`
	Port              int    `envconfig:"POSTGRES_PORT"`
	User              string `envconfig:"POSTGRES_USER"`
	Password          string `envconfig:"POSTGRES_PASSWORD"`
	Database          string `envconfig:"POSTGRES_DATABASE"`
	SSLMode           string `envconfig:"POSTGRES_SSL_MODE"`
	MaxOpenConnection int    `envconfig:"POSTGRES_MAX_OPEN_CONNECTION"`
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
