package handler

import (
	"io"
	"math/big"
	"mother-service/config"
	"mother-service/internal/usecase/mocks"
	"mother-service/pkg"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestNewFactorialHandler(t *testing.T) {
	cfg, err := config.LoadConfig()
	assert.Nil(t, err)

	t.Run("nil service", func(t *testing.T) {
		h := NewFactorialHandler(nil, &cfg)
		require.Nil(t, h.factorialService)
	})
	t.Run("valid service", func(t *testing.T) {
		h := NewFactorialHandler(&mocks.FactorialService{}, &cfg)
		require.NotNil(t, h.factorialService)
	})
}

func TestCalculate(t *testing.T) {
	t.Run("zero is not allowed", func(t *testing.T) {
		cfg, err := config.LoadConfig()
		assert.Nil(t, err)
		app := fiber.New(fiber.Config{
			ErrorHandler: func(c *fiber.Ctx, err error) error {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": err.Error(),
				})
			},
		})
		mockSvc := new(mocks.FactorialService)
		mockSvc.On("Calculate", mock.Anything, big.NewInt(0), "").Return(nil, pkg.ErrNumberTooSmall)
		h := NewFactorialHandler(mockSvc, &cfg)

		app.Post("/factorial/calc", h.Calculate())

		reqBody := `{"input": "0"}`
		req := httptest.NewRequest(http.MethodPost, "/factorial/calc", strings.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")

		resp, _ := app.Test(req)
		defer resp.Body.Close()
		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
		bts, _ := io.ReadAll(resp.Body)
		require.Contains(t, string(bts), InvalidFactorialInput)
		mockSvc.AssertCalled(t, "Calculate", mock.Anything, big.NewInt(0), "")
	})
	t.Run("negative numbers are not allowed", func(t *testing.T) {
		cfg, err := config.LoadConfig()
		assert.Nil(t, err)
		app := fiber.New(fiber.Config{
			ErrorHandler: func(c *fiber.Ctx, err error) error {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": err.Error(),
				})
			},
		})
		mockSvc := new(mocks.FactorialService)
		mockSvc.On("Calculate", mock.Anything, big.NewInt(-1), "").Return(nil, pkg.ErrNumberTooSmall)
		h := NewFactorialHandler(mockSvc, &cfg)

		app.Post("/factorial/calc", h.Calculate())

		reqBody := `{"input": "-1"}`
		req := httptest.NewRequest(http.MethodPost, "/factorial/calc", strings.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")

		resp, _ := app.Test(req)
		defer resp.Body.Close()
		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
		bts, _ := io.ReadAll(resp.Body)
		require.Contains(t, string(bts), InvalidFactorialInput)
		mockSvc.AssertCalled(t, "Calculate", mock.Anything, big.NewInt(-1), "")
	})
	t.Run("floating numbers are not allowed", func(t *testing.T) {
		cfg, err := config.LoadConfig()
		assert.Nil(t, err)
		app := fiber.New(fiber.Config{
			ErrorHandler: func(c *fiber.Ctx, err error) error {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": err.Error(),
				})
			},
		})
		mockSvc := new(mocks.FactorialService)
		h := NewFactorialHandler(mockSvc, &cfg)

		app.Post("/factorial/calc", h.Calculate())

		reqBody := `{"input": "1.2"}`
		req := httptest.NewRequest(http.MethodPost, "/factorial/calc", strings.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")

		resp, _ := app.Test(req)
		defer resp.Body.Close()
		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
		bts, _ := io.ReadAll(resp.Body)
		require.Contains(t, string(bts), InvalidFactorialInput)
	})

	t.Run("non numeric strings are not allowed", func(t *testing.T) {
		cfg, err := config.LoadConfig()
		assert.Nil(t, err)
		app := fiber.New(fiber.Config{
			ErrorHandler: func(c *fiber.Ctx, err error) error {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": err.Error(),
				})
			},
		})
		mockSvc := new(mocks.FactorialService)
		h := NewFactorialHandler(mockSvc, &cfg)

		app.Post("/factorial/calc", h.Calculate())

		reqBody := `{"input": "this is a string"}`
		req := httptest.NewRequest(http.MethodPost, "/factorial/calc", strings.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")

		resp, _ := app.Test(req)
		defer resp.Body.Close()
		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
		bts, _ := io.ReadAll(resp.Body)
		require.Contains(t, string(bts), InvalidFactorialInput)
	})
	t.Run("max allowed number exceeded", func(t *testing.T) {
		cfg, err := config.LoadConfig()
		assert.Nil(t, err)
		app := fiber.New(fiber.Config{
			ErrorHandler: func(c *fiber.Ctx, err error) error {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": err.Error(),
				})
			},
		})
		mockSvc := new(mocks.FactorialService)
		h := NewFactorialHandler(mockSvc, &cfg)
		mockSvc.On("Calculate", mock.Anything, big.NewInt(100_001), "").Return(nil, pkg.ErrNumberTooLarge)

		app.Post("/factorial/calc", h.Calculate())

		reqBody := `{"input": "100001"}`
		req := httptest.NewRequest(http.MethodPost, "/factorial/calc", strings.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")

		resp, _ := app.Test(req)
		defer resp.Body.Close()
		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
		bts, _ := io.ReadAll(resp.Body)
		require.Contains(t, string(bts), MaxInputExceeded)
		mockSvc.AssertCalled(t, "Calculate", mock.Anything, big.NewInt(100_001), "")
	})
	t.Run("input is required", func(t *testing.T) {
		cfg, err := config.LoadConfig()
		assert.Nil(t, err)
		app := fiber.New(fiber.Config{
			ErrorHandler: func(c *fiber.Ctx, err error) error {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": err.Error(),
				})
			},
		})
		mockSvc := new(mocks.FactorialService)

		h := NewFactorialHandler(mockSvc, &cfg)

		app.Post("/factorial/calc", h.Calculate())

		reqBody := `{"mgh": 21}`
		req := httptest.NewRequest(http.MethodPost, "/factorial/calc", strings.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")

		resp, _ := app.Test(req)
		defer resp.Body.Close()
		require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
		bts, _ := io.ReadAll(resp.Body)
		require.Contains(t, string(bts), InputIsRequired)
	})
	t.Run("unexpected error", func(t *testing.T) {
		cfg, err := config.LoadConfig()
		assert.Nil(t, err)
		app := fiber.New(fiber.Config{
			ErrorHandler: func(c *fiber.Ctx, err error) error {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": err.Error(),
				})
			},
		})
		mockSvc := new(mocks.FactorialService)
		h := NewFactorialHandler(mockSvc, &cfg)
		mockSvc.On("Calculate", mock.Anything, big.NewInt(20), "").Return(nil, pkg.ErrInternalServerError)

		app.Post("/factorial/calc", h.Calculate())

		reqBody := `{"input": "20"}`
		req := httptest.NewRequest(http.MethodPost, "/factorial/calc", strings.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")

		resp, _ := app.Test(req)
		defer resp.Body.Close()
		require.Equal(t, http.StatusInternalServerError, resp.StatusCode)
		bts, _ := io.ReadAll(resp.Body)
		require.Contains(t, string(bts), InternalServerError)
		mockSvc.AssertCalled(t, "Calculate", mock.Anything, big.NewInt(20), "")
	})

	t.Run("done", func(t *testing.T) {
		cfg, err := config.LoadConfig()
		assert.Nil(t, err)
		app := fiber.New(fiber.Config{
			ErrorHandler: func(c *fiber.Ctx, err error) error {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": err.Error(),
				})
			},
		})
		mockSvc := new(mocks.FactorialService)
		h := NewFactorialHandler(mockSvc, &cfg)
		mockSvc.On("Calculate", mock.Anything, big.NewInt(2), "").Return(big.NewInt(2), nil)

		app.Post("/factorial/calc", h.Calculate())

		reqBody := `{"input": "2"}`
		req := httptest.NewRequest(http.MethodPost, "/factorial/calc", strings.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")

		resp, _ := app.Test(req)
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)
	})
	t.Run("get Test-Service-Id header", func(t *testing.T) {
		cfg, err := config.LoadConfig()
		assert.Nil(t, err)
		expectedTestServiceId := "22"

		app := fiber.New(fiber.Config{
			ErrorHandler: func(c *fiber.Ctx, err error) error {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": err.Error(),
				})
			},
		})
		mockSvc := new(mocks.FactorialService)
		mockSvc.On("Calculate", mock.Anything, big.NewInt(1), mock.MatchedBy(func(testServiceId string) bool {
			return testServiceId == expectedTestServiceId
		})).Return(big.NewInt(1), nil)
		h := NewFactorialHandler(mockSvc, &cfg)

		app.Post("/factorial/calc", h.Calculate())

		reqBody := `{"input": "1"}`
		req := httptest.NewRequest(http.MethodPost, "/factorial/calc", strings.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Test-Service-Id", expectedTestServiceId)

		resp, _ := app.Test(req)
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)
		mockSvc.AssertCalled(t, "Calculate", mock.Anything, big.NewInt(1), expectedTestServiceId)
	})
}
