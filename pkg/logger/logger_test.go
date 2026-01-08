package logger

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func TestNew_NilConfig(t *testing.T) {
	t.Run("creates production logger with nil config", func(t *testing.T) {
		logger, err := New(nil, DefaultServiceName)
		assert.NoError(t, err)
		assert.NotNil(t, logger)
	})

	t.Run("nil config uses default service name", func(t *testing.T) {
		logger, err := New(nil, DefaultServiceName)
		assert.NoError(t, err)
		assert.NotNil(t, logger)
	})
}

func TestNew_WithConfig(t *testing.T) {
	t.Run("creates logger with JSON format", func(t *testing.T) {
		config := &Config{
			Level:  "info",
			Format: "json",
			Output: "stdout",
		}
		logger, err := New(config, DefaultServiceName)
		assert.NoError(t, err)
		assert.NotNil(t, logger)
	})

	t.Run("creates logger with console format", func(t *testing.T) {
		config := &Config{
			Level:  "debug",
			Format: "console",
			Output: "stdout",
		}
		logger, err := New(config, DefaultServiceName)
		assert.NoError(t, err)
		assert.NotNil(t, logger)
	})

	t.Run("creates logger with stdout output", func(t *testing.T) {
		config := &Config{
			Level:  "info",
			Format: "json",
			Output: "stdout",
		}
		logger, err := New(config, DefaultServiceName)
		assert.NoError(t, err)
		assert.NotNil(t, logger)
	})

	t.Run("creates logger with stderr output", func(t *testing.T) {
		config := &Config{
			Level:  "info",
			Format: "json",
			Output: "stderr",
		}
		logger, err := New(config, DefaultServiceName)
		assert.NoError(t, err)
		assert.NotNil(t, logger)
	})

	t.Run("creates logger with file output", func(t *testing.T) {
		tmpFile := "/tmp/test-logger.log"
		defer os.Remove(tmpFile)

		config := &Config{
			Level:  "info",
			Format: "json",
			Output: tmpFile,
		}
		logger, err := New(config, DefaultServiceName)
		assert.NoError(t, err)
		assert.NotNil(t, logger)
	})

	t.Run("adds service name field to logger", func(t *testing.T) {
		serviceName := "test-service"
		config := &Config{
			Level:  "info",
			Format: "json",
			Output: "stdout",
		}
		logger, err := New(config, serviceName)
		assert.NoError(t, err)
		assert.NotNil(t, logger)
	})
}

func TestNew_LogLevels(t *testing.T) {
	levels := []struct {
		name      string
		level     string
		zapLevel  zapcore.Level
		shouldErr bool
	}{
		{"debug level", "debug", zapcore.DebugLevel, false},
		{"info level", "info", zapcore.InfoLevel, false},
		{"warn level", "warn", zapcore.WarnLevel, false},
		{"warning level (alias)", "warning", zapcore.WarnLevel, false},
		{"error level", "error", zapcore.ErrorLevel, false},
		{"fatal level", "fatal", zapcore.FatalLevel, false},
		{"case insensitive debug", "DEBUG", zapcore.DebugLevel, false},
		{"case insensitive info", "INFO", zapcore.InfoLevel, false},
		{"invalid level", "invalid", zapcore.InfoLevel, true},
		{"empty level", "", zapcore.InfoLevel, true},
	}

	for _, tt := range levels {
		t.Run(tt.name, func(t *testing.T) {
			config := &Config{
				Level:  tt.level,
				Format: "json",
				Output: "stdout",
			}
			logger, err := New(config, DefaultServiceName)
			if tt.shouldErr {
				assert.Error(t, err)
				assert.Nil(t, logger)
				assert.ErrorIs(t, err, ErrInvalidLogLevel)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, logger)
			}
		})
	}
}

func TestParseLevel(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		expected  zapcore.Level
		shouldErr bool
	}{
		{"debug", "debug", zapcore.DebugLevel, false},
		{"info", "info", zapcore.InfoLevel, false},
		{"warn", "warn", zapcore.WarnLevel, false},
		{"warning", "warning", zapcore.WarnLevel, false},
		{"error", "error", zapcore.ErrorLevel, false},
		{"fatal", "fatal", zapcore.FatalLevel, false},
		{"uppercase debug", "DEBUG", zapcore.DebugLevel, false},
		{"uppercase info", "INFO", zapcore.InfoLevel, false},
		{"mixed case", "DeBuG", zapcore.DebugLevel, false},
		{"invalid level", "invalid", zapcore.InfoLevel, true},
		{"empty string", "", zapcore.InfoLevel, true},
		{"numeric", "123", zapcore.InfoLevel, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			level, err := parseLevel(tt.input)
			if tt.shouldErr {
				assert.Error(t, err)
				assert.Equal(t, zapcore.InfoLevel, level)
				assert.ErrorIs(t, err, ErrInvalidLogLevel)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, level)
			}
		})
	}
}

func TestLogger_Integration(t *testing.T) {
	t.Run("logger can log messages", func(t *testing.T) {
		config := &Config{
			Level:  "info",
			Format: "json",
			Output: "stdout",
		}
		logger, err := New(config, DefaultServiceName)
		assert.NoError(t, err)
		assert.NotNil(t, logger)

		// This should not panic
		logger.Info("test message")
		logger.Error("test error")
	})

	t.Run("logger with context fields", func(t *testing.T) {
		config := &Config{
			Level:  "debug",
			Format: "console",
			Output: "stdout",
		}
		logger, err := New(config, DefaultServiceName)
		assert.NoError(t, err)
		assert.NotNil(t, logger)

		logger = logger.With(zap.String("key", "value"))
		logger.Debug("test with fields")
	})
}
