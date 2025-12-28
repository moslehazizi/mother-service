package handler

import (
	"encoding/json"
	"io"
	"mother-service/config"
	"mother-service/internal/server/dto/response"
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

	t.Run("zero is not allowed", func(t *testing.T) {
		mockSvc.On("Calculate", mock.Anything, uint64(0), "").Return(uint64(0), pkg.ErrNumberTooSmall)
		h := NewFactorialHandler(mockSvc, &cfg)

		app.Post("/factorial/calc", h.Calculate())

		reqBody := `{"input": 0}`
		req := httptest.NewRequest(http.MethodPost, "/factorial/calc", strings.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")

		resp, _ := app.Test(req)
		defer resp.Body.Close()
		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
		bts, _ := io.ReadAll(resp.Body)
		require.Contains(t, string(bts), InvalidFactorialInput)
	})
	t.Run("negative numbers are not allowed", func(t *testing.T) {
		h := NewFactorialHandler(mockSvc, &cfg)

		app.Post("/factorial/calc", h.Calculate())

		reqBody := `{"input": -1}`
		req := httptest.NewRequest(http.MethodPost, "/factorial/calc", strings.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")

		resp, _ := app.Test(req)
		defer resp.Body.Close()
		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
		bts, _ := io.ReadAll(resp.Body)
		require.Contains(t, string(bts), InvalidFactorialInput)
	})
	t.Run("floating numbers are not allowed", func(t *testing.T) {
		h := NewFactorialHandler(mockSvc, &cfg)

		app.Post("/factorial/calc", h.Calculate())

		reqBody := `{"input": 1.2}`
		req := httptest.NewRequest(http.MethodPost, "/factorial/calc", strings.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")

		resp, _ := app.Test(req)
		defer resp.Body.Close()
		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
		bts, _ := io.ReadAll(resp.Body)
		require.Contains(t, string(bts), InvalidFactorialInput)
	})
	t.Run("strings are not allowed", func(t *testing.T) {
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
		h := NewFactorialHandler(mockSvc, &cfg)
		mockSvc.On("Calculate", mock.Anything, uint64(21), "").Return(uint64(0), pkg.ErrNumberTooLarge)

		app.Post("/factorial/calc", h.Calculate())

		reqBody := `{"input": 21}`
		req := httptest.NewRequest(http.MethodPost, "/factorial/calc", strings.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")

		resp, _ := app.Test(req)
		defer resp.Body.Close()
		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
		bts, _ := io.ReadAll(resp.Body)
		require.Contains(t, string(bts), MaxInputExceeded)
	})
	t.Run("input is required", func(t *testing.T) {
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
		h := NewFactorialHandler(mockSvc, &cfg)
		mockSvc.On("Calculate", mock.Anything, uint64(20), "").Return(uint64(0), pkg.ErrInternalServerError)

		app.Post("/factorial/calc", h.Calculate())

		reqBody := `{"input": 20}`
		req := httptest.NewRequest(http.MethodPost, "/factorial/calc", strings.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")

		resp, _ := app.Test(req)
		defer resp.Body.Close()
		require.Equal(t, http.StatusInternalServerError, resp.StatusCode)
		bts, _ := io.ReadAll(resp.Body)
		require.Contains(t, string(bts), InternalServerError)
	})

	t.Run("done", func(t *testing.T) {
		h := NewFactorialHandler(mockSvc, &cfg)
		mockSvc.On("Calculate", mock.Anything, uint64(2), "").Return(uint64(2), nil)

		app.Post("/factorial/calc", h.Calculate())

		reqBody := `{"input": 2}`
		req := httptest.NewRequest(http.MethodPost, "/factorial/calc", strings.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")

		resp, _ := app.Test(req)
		defer resp.Body.Close()
		bts, _ := io.ReadAll(resp.Body)
		require.Equal(t, http.StatusOK, resp.StatusCode)

		result := &response.FactorialResponse{}

		err := json.Unmarshal(bts, result)
		require.Nil(t, err)

		require.Equal(t, result.Factorial, uint64(2))
	})
}
