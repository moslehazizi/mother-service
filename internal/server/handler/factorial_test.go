package handler

import (
	"encoding/json"
	"mother-service/internal/usecase/mocks"
	"mother-service/pkg"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestFactorialHandler(t *testing.T) {
	tests := []struct {
		name     string
		input    uint
		result   uint
		httpCode int
		err      error
	}{
		{name: "test1", input: 0, result: 0, httpCode: 500, err: pkg.ErrNumberTooSmall},
		{name: "test2", input: 1, result: 1, httpCode: 200, err: nil},
		{name: "test3", input: 5, result: 120, httpCode: 200, err: nil},
		{name: "test4", input: 20, result: 2432902008176640000, httpCode: 200, err: nil},
		{name: "test5", input: 21, result: 0, httpCode: 500, err: pkg.ErrNumberTooLarge},
		{name: "test6", input: 100, result: 0, httpCode: 500, err: pkg.ErrNumberTooLarge},
	}

	for _, test := range tests {
		app := fiber.New(fiber.Config{
			ErrorHandler: func(c *fiber.Ctx, err error) error {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": err.Error(),
				})
			},
		})
		mockSvc := new(mocks.FactorialService)

		t.Run(test.name, func(t *testing.T) {
			mockSvc.On("CaculateAndSave", mock.Anything, uint(test.input)).Return(uint(test.result), test.err)

			app.Post("/factorial/calc", factorialHandler(mockSvc))

			reqBody := "{\"input\":" + strconv.Itoa(int(test.input)) + "}"
			req := httptest.NewRequest(http.MethodPost, "/factorial/calc", strings.NewReader(reqBody))
			req.Header.Set("Content-Type", "application/json")

			resp, _ := app.Test(req)
			require.Equal(t, test.httpCode, resp.StatusCode)
			var body map[string]any
			require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))

			if test.httpCode == http.StatusOK {
				require.Equal(t, float64(test.result), body["factorial"])
			} else {
				require.Nil(t, body["factorial"])
				require.Contains(t, body, "error")
			}

			mockSvc.AssertExpectations(t)
		})
	}
}
