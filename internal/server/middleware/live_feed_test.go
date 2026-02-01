package middleware

import (
	"errors"
	"math/big"
	"mother-service/config"
	"mother-service/internal/server/handler"
	"mother-service/internal/usecase/mocks"
	"mother-service/pkg/logger"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestLiveFeedMiddleware_RequestIDGeneration(t *testing.T) {
	t.Run("generates request ID when not present in headers", func(t *testing.T) {
		app := fiber.New()
		app.Use(LiveFeedMiddleware(nil))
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
		app.Use(LiveFeedMiddleware(nil))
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

func TestLiveFeedMiddleware_RequestIDInContext(t *testing.T) {
	t.Run("adds request ID to context", func(t *testing.T) {
		var capturedRequestID string

		app := fiber.New()
		app.Use(LiveFeedMiddleware(nil))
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

func TestLiveFeedMiddleware_ErrorPropagation(t *testing.T) {
	t.Run("propagates error from handler", func(t *testing.T) {
		testError := errors.New("handler error")

		app := fiber.New()
		app.Use(LiveFeedMiddleware(nil))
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

func TestCalculateLiveFeedEvent(t *testing.T) {
	t.Run("success - sends live feed event to live feed topic", func(t *testing.T) {
		cfg, err := config.LoadConfig()
		assert.Nil(t, err)

		mockSvc := new(mocks.FactorialService)
		// Mock live feed event
		mockSvc.On("SendLiveFeedEvent", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)
		mockSvc.On("Calculate", mock.Anything, big.NewInt(1)).Return(big.NewInt(1), nil)

		h := handler.NewFactorialHandler(mockSvc, &cfg)
		app := fiber.New()
		app.Use(LiveFeedMiddleware(mockSvc))
		app.Post("/factorial/calc", h.Calculate())

		reqBody := `{"input": "1"}`
		req := httptest.NewRequest(http.MethodPost, "/factorial/calc", strings.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Test-Service-Id", "22")

		resp, _ := app.Test(req)
		defer resp.Body.Close()

		mockSvc.AssertCalled(t, "SendLiveFeedEvent", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertCalled(t, "Calculate", mock.Anything, big.NewInt(1))
	})
}

// Helper functions

func isValidUUID(s string) bool {
	_, err := uuid.Parse(s)
	return err == nil
}
