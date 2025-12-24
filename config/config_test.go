package config

import (
	"os"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoadConfig(t *testing.T) {
	t.Run("success fetch config", func(t *testing.T) {
		expectedPort := 8080
		expectedKafkaHost := "127.0.0.1"
		expectedKafkaPort := 9092

		os.Setenv("HTTP_PORT", strconv.Itoa(expectedPort))
		os.Setenv("KAFKA_HOST", expectedKafkaHost)
		os.Setenv("KAFKA_PORT", strconv.Itoa(expectedKafkaPort))

		cfg, err := LoadConfig()

		assert.NoError(t, err)
		assert.Equal(t, cfg.Server.Port, expectedPort)
		assert.Equal(t, cfg.Kafka.Host, expectedKafkaHost)
		assert.Equal(t, cfg.Kafka.Port, expectedKafkaPort)
	})

	t.Run("check default values config", func(t *testing.T) {
		expectedDefaultPort := 8080

		cfg, err := LoadConfig()

		assert.NoError(t, err)
		assert.Equal(t, cfg.Server.Port, expectedDefaultPort)
	})
}
