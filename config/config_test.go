package config

import (
	"os"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoadConfig(t *testing.T) {
	t.Run("success fetch http config", func(t *testing.T) {
		expectedPort := 8080

		os.Setenv("HTTP_PORT", strconv.Itoa(expectedPort))

		cfg, err := LoadConfig()

		assert.NoError(t, err)
		assert.Equal(t, cfg.Server.Port, expectedPort)
	})
	t.Run("success fetch kafka config", func(t *testing.T) {
		expectedKafkaHost := "127.0.0.1"
		expectedKafkaPort := 9092

		os.Setenv("KAFKA_HOST", expectedKafkaHost)
		os.Setenv("KAFKA_PORT", strconv.Itoa(expectedKafkaPort))

		cfg, err := LoadConfig()

		assert.NoError(t, err)
		assert.Equal(t, cfg.Kafka.Host, expectedKafkaHost)
		assert.Equal(t, cfg.Kafka.Port, expectedKafkaPort)
	})
	t.Run("success fetch postgres config", func(t *testing.T) {
		expectedPostgresHost := "127.0.0.1"
		expectedPostgresPort := 5432
		expectedPostgresUser := "postgres"
		expectedPostgresPassword := "1234$*&^3249M"
		expectedPostgresDatabase := "mother"
		expectedPostgresSSLMode := "off"
		expectedPostgresMaxOpenConnection := 100

		os.Setenv("POSTGRES_HOST", expectedPostgresHost)
		os.Setenv("POSTGRES_PORT", strconv.Itoa(expectedPostgresPort))
		os.Setenv("POSTGRES_USER", expectedPostgresUser)
		os.Setenv("POSTGRES_PASSWORD", expectedPostgresPassword)
		os.Setenv("POSTGRES_DATABASE", expectedPostgresDatabase)
		os.Setenv("POSTGRES_SSL_MODE", expectedPostgresSSLMode)
		os.Setenv("POSTGRES_MAX_OPEN_CONNECTION", strconv.Itoa(expectedPostgresMaxOpenConnection))

		cfg, err := LoadConfig()

		assert.NoError(t, err)
		assert.Equal(t, cfg.Postgres.Host, expectedPostgresHost)
		assert.Equal(t, cfg.Postgres.Port, expectedPostgresPort)
		assert.Equal(t, cfg.Postgres.User, expectedPostgresUser)
		assert.Equal(t, cfg.Postgres.Password, expectedPostgresPassword)
		assert.Equal(t, cfg.Postgres.Database, expectedPostgresDatabase)
		assert.Equal(t, cfg.Postgres.SSLMode, expectedPostgresSSLMode)
		assert.Equal(t, cfg.Postgres.MaxOpenConnection, expectedPostgresMaxOpenConnection)
	})

	t.Run("check default values config", func(t *testing.T) {
		expectedDefaultPort := 8080

		cfg, err := LoadConfig()

		assert.NoError(t, err)
		assert.Equal(t, cfg.Server.Port, expectedDefaultPort)
	})
}
