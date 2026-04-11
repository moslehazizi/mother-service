package config

import (
	"fmt"
	"mother-service/pkg"
	"strings"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type StringSlice []string

func (ss *StringSlice) Set(value string) error {
	if value == "" {
		*ss = []string{"http", "https"}
	} else {
		parts := strings.Split(value, ",")
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
		}
		*ss = parts
	}

	return nil
}

type Config struct {
	ServiceName string `envconfig:"SERVICE_NAME"`
	Server      Server
	Kafka       Kafka
	Postgres    Postgres
	Logger      Logger
	Otlp        Otlp
}

type Otlp struct {
	GRPCPort int    `envconfig:"OTLP_GRPC_PORT"`
	GRPCHost string `envconfig:"OTLP_GRPC_HOST"`
}

type Server struct {
	ServiceId                   string        `envconfig:"SERVICE_ID" default:"1"`
	Port                        int           `envconfig:"HTTP_PORT" default:"8080"`
	SwaggerHost                 string        `envconfig:"SWAGGER_HOST" default:"localhost"`
	SwaggerScheme               StringSlice   `envconfig:"SWAGGER_SCHEME" default:"http,https"`
	SwaggerDocJSON              string        `envconfig:"SWAGGER_DOC_JSON" default:"doc.json"`
	PostBodyLimit               int           `envconfig:"HTTP_POST_BODY_LIMIT" default:"4096"` // 4096 = 4KB
	ReadTimeout                 time.Duration `envconfig:"HTTP_READ_TIMEOUT" default:"10s"`
	WriteTimeout                time.Duration `envconfig:"HTTP_WRITE_TIMEOUT" default:"20s"`
	RateLimitMaxRequest         int           `envconfig:"HTTP_RATE_LIMIT_MAX_REQUEST" default:"50000"`
	RateLimitExpirationDuration time.Duration `envconfig:"HTTP_RATE_LIMIT_EXPIRATION_DURATION" default:"1m"`
	ShutdownTimeout             time.Duration `envconfig:"HTTP_SHUTDOWN_TIMEOUT" default:"30s"`
	ErrorInjectionRate          float64       `envconfig:"HTTP_ERROR_INJECTION_RATE" default:"0.0"`
	DelayInjectionRate          float64       `envconfig:"HTTP_DELAY_INJECTION_RATE" default:"0.0"`
	DelayInjectionDurationMin   time.Duration `envconfig:"HTTP_DELAY_INJECTION_DURATION_MIN" default:"0ms"`
	DelayInjectionDurationMax   time.Duration `envconfig:"HTTP_DELAY_INJECTION_DURATION_MAX" default:"0ms"`
}

type Kafka struct {
	Host              string        `envconfig:"KAFKA_HOST"`
	Port              int           `envconfig:"KAFKA_PORT"`
	Username          string        `envconfig:"KAFKA_USERNAME"`
	Password          string        `envconfig:"KAFKA_PASSWORD" json:"-"`
	DatabaseTopic     string        `envconfig:"KAFKA_DATABASE_TOPIC"`
	LiveFeedTopic     string        `envconfig:"KAFKA_LIVE_FEED_TOPIC"`
	DialerTimeout     time.Duration `envconfig:"KAFKA_DIALER_TIMEOUT" default:"10s"`
	MaxBytes          int           `envconfig:"KAFKA_MAX_BYTES" default:"10485760"` // 10MB = 10 * 1024 * 1024
	BatchTimeout      time.Duration `envconfig:"KAFKA_BATCH_TIMEOUT" default:"5ms"`
	BatchSize         int           `envconfig:"KAFKA_BATCH_SIZE" default:"1000"`
	BatchBytes        int           `envconfig:"KAFKA_BATCH_BYTES" default:"1000000"` // 1MB = 1e6
	MaxAttempts       int           `envconfig:"KAFKA_MAX_ATTEMPTS" default:"10"`
	WriteTimeout      time.Duration `envconfig:"KAFKA_WRITE_TIME_OUT" default:"1ms"`
	AttemptsSleepTime time.Duration `envconfig:"KAFKA_ATTEMPTS_SLEEP_TIME" default:"100ms"`
	ConsumerGroup     string        `envconfig:"KAFKA_CONSUMER_GROUP" default:"factorial-consumer-group"`
}

type Postgres struct {
	Host               string        `envconfig:"POSTGRES_HOST"`
	Port               int           `envconfig:"POSTGRES_PORT"`
	User               string        `envconfig:"POSTGRES_USER"`
	Password           string        `envconfig:"POSTGRES_PASSWORD" json:"-"`
	Database           string        `envconfig:"POSTGRES_DATABASE"`
	Table              string        `envconfig:"POSTGRES_TABLE"`
	SSLMode            string        `envconfig:"POSTGRES_SSL_MODE"`
	MaxOpenConnection  int           `envconfig:"POSTGRES_MAX_OPEN_CONNECTION"`
	MaxIdleConnections int           `envconfig:"POSTGRES_MAX_IDLE_CONNECTIONS"`
	ConnMaxLifetime    time.Duration `envconfig:"POSTGRES_CONN_MAX_LIFETIME"`
	ConnMaxIdleTime    time.Duration `envconfig:"POSTGRES_CONN_MAX_IDLE_TIME"`
}

type Logger struct {
	Level  string `envconfig:"LOG_LEVEL" default:"info"`
	Format string `envconfig:"LOG_FORMAT" default:"json"` // json or console
	Output string `envconfig:"LOG_OUTPUT" default:"stdout"`
}

// var GlobalConfigInstance *Config

func LoadConfig() (Config, error) {
	cfg := Config{}
	err := envconfig.Process("", &cfg)

	if err != nil {
		return Config{}, fmt.Errorf("%w: %w", pkg.ErrFailedToLoadConfig, err)
	}

	return cfg, nil
}
