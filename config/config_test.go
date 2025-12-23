package config

import (
	"os"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoadConfig(t *testing.T) {
	t.Run("success fetch config", func(t *testing.T) {
		expectedHost := "localhost"
		expectedPort := 8080

		os.Setenv("HTTP_HOST", expectedHost)
		os.Setenv("HTTP_PORT", strconv.Itoa(expectedPort))

		cfg, err := LoadConfig()

		assert.NoError(t, err)
		assert.Equal(t, cfg.Server.Host, expectedHost)
		assert.Equal(t, cfg.Server.Port, expectedPort)
	})

	t.Run("check default values config", func(t *testing.T) {
		expectedDefaultHost := "localhost"
		expectedDefaultPort := 8080

		cfg, err := LoadConfig()

		assert.NoError(t, err)
		assert.Equal(t, cfg.Server.Host, expectedDefaultHost)
		assert.Equal(t, cfg.Server.Port, expectedDefaultPort)
	})
}
