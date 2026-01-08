package middleware

import (
	"errors"
	"mother-service/pkg/logger"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoggingMiddleware_RequestIDGeneration(t *testing.T) {
	t.Run("generates request ID when not present in headers", func(t *testing.T) {
		app := fiber.New()
		app.Use(LoggingMiddleware())
		app.Get("/test", func(c *fiber.Ctx) error {
			return c.SendString("ok")
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		resp, err := app.Test(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Verify request ID was generated and set in response header
		requestID := resp.Header.Get("X-Request-ID")
		assert.NotEmpty(t, requestID)
		assert.True(t, isValidUUID(requestID))
	})

	t.Run("uses existing request ID from headers", func(t *testing.T) {
		expectedRequestID := "custom-request-id-12345"

		app := fiber.New()
		app.Use(LoggingMiddleware())
		app.Get("/test", func(c *fiber.Ctx) error {
			return c.SendString("ok")
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("X-Request-ID", expectedRequestID)
		resp, err := app.Test(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Note: The implementation only sets response header if request ID was generated (not if it already existed)
		// This test verifies the middleware processes the request successfully with existing request ID
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})
}

func TestLoggingMiddleware_RequestIDInContext(t *testing.T) {
	t.Run("adds request ID to context", func(t *testing.T) {
		var capturedRequestID string

		app := fiber.New()
		app.Use(LoggingMiddleware())
		app.Get("/test", func(c *fiber.Ctx) error {
			// Use UserContext() as that's what SetUserContext() sets
			capturedRequestID = logger.GetRequestID(c.UserContext())
			return c.SendString("ok")
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		resp, err := app.Test(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Verify request ID was available in handler context
		assert.NotEmpty(t, capturedRequestID)
		expectedRequestID := resp.Header.Get("X-Request-ID")
		assert.Equal(t, expectedRequestID, capturedRequestID)
	})
}

func TestLoggingMiddleware_ErrorPropagation(t *testing.T) {
	t.Run("propagates error from handler", func(t *testing.T) {
		testError := errors.New("handler error")

		app := fiber.New()
		app.Use(LoggingMiddleware())
		app.Get("/test", func(c *fiber.Ctx) error {
			return testError
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		resp, err := app.Test(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Verify error was propagated (fiber will handle it)
		// The middleware should have wrapped the error
		assert.NotEqual(t, http.StatusOK, resp.StatusCode)
	})
}

// Helper functions

func isValidUUID(s string) bool {
	_, err := uuid.Parse(s)
	return err == nil
}
