package logger

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestWithRequestID(t *testing.T) {
	t.Run("adds request_id to context", func(t *testing.T) {
		ctx := context.Background()
		requestID := "req-123"
		ctx = WithRequestID(ctx, requestID)

		retrieved := GetRequestID(ctx)
		assert.Equal(t, requestID, retrieved)
	})

	t.Run("can retrieve request_id from context", func(t *testing.T) {
		ctx := context.Background()
		requestID := "test-request-id"
		ctx = WithRequestID(ctx, requestID)

		result := GetRequestID(ctx)
		assert.Equal(t, requestID, result)
	})

	t.Run("empty context returns empty request_id", func(t *testing.T) {
		ctx := context.Background()
		result := GetRequestID(ctx)
		assert.Empty(t, result)
	})
}

func TestWithCorrelationID(t *testing.T) {
	t.Run("adds correlation_id to context", func(t *testing.T) {
		ctx := context.Background()
		correlationID := "corr-456"
		ctx = WithCorrelationID(ctx, correlationID)

		retrieved := GetCorrelationID(ctx)
		assert.Equal(t, correlationID, retrieved)
	})

	t.Run("can retrieve correlation_id from context", func(t *testing.T) {
		ctx := context.Background()
		correlationID := "test-correlation-id"
		ctx = WithCorrelationID(ctx, correlationID)

		result := GetCorrelationID(ctx)
		assert.Equal(t, correlationID, result)
	})

	t.Run("empty context returns empty correlation_id", func(t *testing.T) {
		ctx := context.Background()
		result := GetCorrelationID(ctx)
		assert.Empty(t, result)
	})
}

func TestWithUserID(t *testing.T) {
	t.Run("adds user_id to context", func(t *testing.T) {
		ctx := context.Background()
		userID := "user-789"
		ctx = WithUserID(ctx, userID)

		retrieved := GetUserID(ctx)
		assert.Equal(t, userID, retrieved)
	})

	t.Run("can retrieve user_id from context", func(t *testing.T) {
		ctx := context.Background()
		userID := "test-user-id"
		ctx = WithUserID(ctx, userID)

		result := GetUserID(ctx)
		assert.Equal(t, userID, result)
	})

	t.Run("empty context returns empty user_id", func(t *testing.T) {
		ctx := context.Background()
		result := GetUserID(ctx)
		assert.Empty(t, result)
	})
}

func TestWithTraceID(t *testing.T) {
	t.Run("adds trace_id to context", func(t *testing.T) {
		ctx := context.Background()
		traceID := "trace-abc"
		ctx = WithTraceID(ctx, traceID)

		retrieved := GetTraceID(ctx)
		assert.Equal(t, traceID, retrieved)
	})

	t.Run("can retrieve trace_id from context", func(t *testing.T) {
		ctx := context.Background()
		traceID := "test-trace-id"
		ctx = WithTraceID(ctx, traceID)

		result := GetTraceID(ctx)
		assert.Equal(t, traceID, result)
	})

	t.Run("empty context returns empty trace_id", func(t *testing.T) {
		ctx := context.Background()
		result := GetTraceID(ctx)
		assert.Empty(t, result)
	})
}

func TestWithSpanID(t *testing.T) {
	t.Run("adds span_id to context", func(t *testing.T) {
		ctx := context.Background()
		spanID := "span-xyz"
		ctx = WithSpanID(ctx, spanID)

		retrieved := GetSpanID(ctx)
		assert.Equal(t, spanID, retrieved)
	})

	t.Run("can retrieve span_id from context", func(t *testing.T) {
		ctx := context.Background()
		spanID := "test-span-id"
		ctx = WithSpanID(ctx, spanID)

		result := GetSpanID(ctx)
		assert.Equal(t, spanID, result)
	})

	t.Run("empty context returns empty span_id", func(t *testing.T) {
		ctx := context.Background()
		result := GetSpanID(ctx)
		assert.Empty(t, result)
	})
}

func TestFieldsFromContext(t *testing.T) {
	t.Run("empty context returns empty fields", func(t *testing.T) {
		ctx := context.Background()
		fields := FieldsFromContext(ctx)
		assert.Empty(t, fields)
	})

	t.Run("returns fields for request_id only", func(t *testing.T) {
		ctx := context.Background()
		ctx = WithRequestID(ctx, "req-123")
		fields := FieldsFromContext(ctx)

		assert.Len(t, fields, 1)
		assert.Contains(t, fields, zap.String(FieldRequestID, "req-123"))
	})

	t.Run("returns fields for correlation_id only", func(t *testing.T) {
		ctx := context.Background()
		ctx = WithCorrelationID(ctx, "corr-456")
		fields := FieldsFromContext(ctx)

		assert.Len(t, fields, 1)
		assert.Contains(t, fields, zap.String(FieldCorrelationID, "corr-456"))
	})

	t.Run("returns fields for user_id only", func(t *testing.T) {
		ctx := context.Background()
		ctx = WithUserID(ctx, "user-789")
		fields := FieldsFromContext(ctx)

		assert.Len(t, fields, 1)
		assert.Contains(t, fields, zap.String(FieldUserID, "user-789"))
	})

	t.Run("returns fields for trace_id only", func(t *testing.T) {
		ctx := context.Background()
		ctx = WithTraceID(ctx, "trace-abc")
		fields := FieldsFromContext(ctx)

		assert.Len(t, fields, 1)
		assert.Contains(t, fields, zap.String(FieldTraceID, "trace-abc"))
	})

	t.Run("returns fields for span_id only", func(t *testing.T) {
		ctx := context.Background()
		ctx = WithSpanID(ctx, "span-xyz")
		fields := FieldsFromContext(ctx)

		assert.Len(t, fields, 1)
		assert.Contains(t, fields, zap.String(FieldSpanID, "span-xyz"))
	})

	t.Run("returns all fields when all are present", func(t *testing.T) {
		ctx := context.Background()
		ctx = WithRequestID(ctx, "req-123")
		ctx = WithCorrelationID(ctx, "corr-456")
		ctx = WithUserID(ctx, "user-789")
		ctx = WithTraceID(ctx, "trace-abc")
		ctx = WithSpanID(ctx, "span-xyz")

		fields := FieldsFromContext(ctx)

		assert.Len(t, fields, 5)
		assert.Contains(t, fields, zap.String(FieldRequestID, "req-123"))
		assert.Contains(t, fields, zap.String(FieldCorrelationID, "corr-456"))
		assert.Contains(t, fields, zap.String(FieldUserID, "user-789"))
		assert.Contains(t, fields, zap.String(FieldTraceID, "trace-abc"))
		assert.Contains(t, fields, zap.String(FieldSpanID, "span-xyz"))
	})

	t.Run("ignores empty string values", func(t *testing.T) {
		ctx := context.Background()
		ctx = WithRequestID(ctx, "")
		ctx = WithCorrelationID(ctx, "corr-456")

		fields := FieldsFromContext(ctx)

		// Should only have correlation_id, not the empty request_id
		assert.Len(t, fields, 1)
		assert.Contains(t, fields, zap.String(FieldCorrelationID, "corr-456"))
	})

	t.Run("ignores non-string values", func(t *testing.T) {
		ctx := context.Background()
		// Add a non-string value directly to context
		type badKey string
		ctx = context.WithValue(ctx, badKey("request_id"), 123)

		fields := FieldsFromContext(ctx)
		assert.Empty(t, fields)
	})
}

func TestWithContext(t *testing.T) {
	t.Run("returns default logger when context has no fields", func(t *testing.T) {
		ctx := context.Background()
		logger := WithContext(ctx)
		assert.NotNil(t, logger)
	})

	t.Run("returns logger with fields from context", func(t *testing.T) {
		ctx := context.Background()
		ctx = WithRequestID(ctx, "req-123")
		ctx = WithCorrelationID(ctx, "corr-456")

		logger := WithContext(ctx)
		assert.NotNil(t, logger)
	})

	t.Run("logger from context can log messages", func(t *testing.T) {
		ctx := context.Background()
		ctx = WithRequestID(ctx, "req-123")
		ctx = WithUserID(ctx, "user-789")

		logger := WithContext(ctx)
		assert.NotNil(t, logger)

		// Should not panic
		logger.Info("test message with context")
	})

	t.Run("works with all context fields", func(t *testing.T) {
		ctx := context.Background()
		ctx = WithRequestID(ctx, "req-123")
		ctx = WithCorrelationID(ctx, "corr-456")
		ctx = WithUserID(ctx, "user-789")
		ctx = WithTraceID(ctx, "trace-abc")
		ctx = WithSpanID(ctx, "span-xyz")

		logger := WithContext(ctx)
		assert.NotNil(t, logger)

		logger.Info("test with all fields")
	})
}

func TestContext_Chaining(t *testing.T) {
	t.Run("can chain multiple context functions", func(t *testing.T) {
		ctx := context.Background()
		ctx = WithRequestID(ctx, "req-1")
		ctx = WithCorrelationID(ctx, "corr-1")
		ctx = WithUserID(ctx, "user-1")
		ctx = WithTraceID(ctx, "trace-1")
		ctx = WithSpanID(ctx, "span-1")

		assert.Equal(t, "req-1", GetRequestID(ctx))
		assert.Equal(t, "corr-1", GetCorrelationID(ctx))
		assert.Equal(t, "user-1", GetUserID(ctx))
		assert.Equal(t, "trace-1", GetTraceID(ctx))
		assert.Equal(t, "span-1", GetSpanID(ctx))
	})

	t.Run("can overwrite values in context", func(t *testing.T) {
		ctx := context.Background()
		ctx = WithRequestID(ctx, "req-1")
		ctx = WithRequestID(ctx, "req-2")

		assert.Equal(t, "req-2", GetRequestID(ctx))
	})
}
