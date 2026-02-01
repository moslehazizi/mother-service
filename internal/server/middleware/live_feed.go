package middleware

import (
	"encoding/json"
	"fmt"
	"log"
	"mother-service/internal/server/dto/request"
	"mother-service/internal/server/dto/response"
	"mother-service/internal/usecase"
	"mother-service/pkg/logger"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	httpStatusServerError = http.StatusInternalServerError // 500
	httpStatusClientError = http.StatusBadRequest          // 400
)

// LiveFeedMiddleware creates a middleware that logs HTTP requests and responses.
// It generates a request ID, adds it to context, and logs structured information.
func LiveFeedMiddleware(factorialService usecase.FactorialService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		// Generate request ID if not present in headers
		requestID := c.Get("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
			c.Set("X-Request-ID", requestID)
		}

		// Add request ID to context for use in handlers and downstream services
		ctx := logger.WithRequestID(c.Context(), requestID)
		c.SetUserContext(ctx)
		// read body
		reqInput := request.FactorialRequest{}
		err := json.Unmarshal(c.Body(), &reqInput)
		if err != nil {
			log.Printf("Failed reading the request body for addCats: %s\n", err)
		}

		// Extract request information
		method := c.Method()
		path := c.Path()
		originalPath := c.OriginalURL()
		clientIP := c.IP()
		userAgent := c.Get("User-Agent")

		// Log incoming request
		zap.L().Info("incoming HTTP request",
			zap.String(logger.FieldRequestID, requestID),
			zap.String(logger.FieldMethod, method),
			zap.String(logger.FieldPath, path),
			zap.String("original_path", originalPath),
			zap.String(logger.FieldClientIP, clientIP),
			zap.String("user_agent", userAgent),
		)

		// Process request
		errNext := c.Next()

		// Calculate duration
		duration := time.Since(start)
		statusCode := c.Response().StatusCode()
		responseSize := len(c.Response().Body())

		// read body
		responseEnt := response.FactorialResponse{}
		err = json.Unmarshal(c.Response().Body(), &responseEnt)
		if err != nil {
			log.Printf("Failed reading the response body: %s\n", err)
		}

		// Prepare log fields
		fields := []zap.Field{
			zap.String(logger.FieldRequestID, requestID),
			zap.String(logger.FieldMethod, method),
			zap.String(logger.FieldPath, path),
			zap.Int(logger.FieldStatusCode, statusCode),
			zap.Int64(logger.FieldDuration, duration.Milliseconds()),
			zap.Int("response_size", responseSize),
			zap.String(logger.FieldClientIP, clientIP),
		}

		// Send Live Feed Event
		if factorialService != nil {
			// get inputNumber
			inputNumber := ""
			if reqInput.Input != nil {
				inputNumber = *reqInput.Input
			}
			// get outputNumber
			err = factorialService.SendLiveFeedEvent(c.Context(), inputNumber, responseEnt.Factorial, statusCode, start, c.Get("Test-Service-Id"))
			if err != nil {
				zap.L().Error("Failed to send live feed",
					zap.String(logger.FieldRequestID, requestID),
					zap.String(logger.FieldMethod, method),
					zap.Int(logger.FieldStatusCode, statusCode),
					zap.Int64(logger.FieldDuration, duration.Milliseconds()),
					zap.Int("response_size", responseSize),
					zap.String(logger.FieldClientIP, clientIP),
					zap.String("user_agent", userAgent),
					zap.String("input", inputNumber),
					zap.Error(err),
				)
				zap.L().Error("Failed to send live feed", fields...)
			}
		}

		// Add error if present
		if errNext != nil {
			fields = append(fields, zap.Error(errNext))
			zap.L().Error("HTTP request completed with error", fields...)
		} else {
			// Log successful request at appropriate level based on status code
			switch {
			case statusCode >= httpStatusServerError:
				zap.L().Error("HTTP request completed with server error", fields...)
			case statusCode >= httpStatusClientError:
				zap.L().Warn("HTTP request completed with client error", fields...)
			default:
				zap.L().Info("HTTP request completed successfully", fields...)
			}
		}

		if errNext != nil {
			return fmt.Errorf("request processing failed: %w", errNext)
		}

		return nil
	}
}
