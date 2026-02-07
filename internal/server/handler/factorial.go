package handler

import (
	"errors"
	"fmt"
	"math/big"
	"mother-service/config"
	"mother-service/internal/server/dto/request"
	"mother-service/internal/usecase"
	"mother-service/pkg"
	"mother-service/pkg/logger"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.uber.org/zap"
)

const (
	InvalidFactorialInput = "عدد صفر، اعداد منفی، اعشاری، و حروف مجاز نمی باشند."
	InternalServerError   = "خطایی در سرور رخ داده است لطفا بعدا تلاش کنید."
	InputIsRequired       = "مقدار ورودی الزامی است."
	base10                = 10
)

var MaxInputExceeded = fmt.Sprintf("حداکثر عدد مجاز %d می باشد.", pkg.MaxAllowedBig)

type FactorialHandler struct {
	factorialService usecase.FactorialService
	config           *config.Config
}

func NewFactorialHandler(factorialService usecase.FactorialService, cfg *config.Config) *FactorialHandler {
	return &FactorialHandler{
		factorialService: factorialService,
		config:           cfg,
	}
}

// Calculate godoc
//
//	@Summary		Calculate factorial
//	@Description	Calculate the factorial of a given number
//	@Tags			factorial
//	@Accept			json
//	@Produce		json
//	@Param			request	body		request.FactorialRequest	true	"Request body with input number"
//	@Success		200		{object}	response.FactorialResponse
//	@Failure		400		{object}	response.ErrorResponse
//	@Failure		422		{object}	response.ErrorResponse
//	@Failure		500		{object}	response.ErrorResponse
//	@Router			/api/v1/factorial/calc [post]
func (h *FactorialHandler) Calculate() fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		tracer := otel.Tracer("handler.factorial")
		spanCtx, span := tracer.Start(ctx.Context(), "Calculate")
		defer span.End()

		requestID := logger.GetRequestID(ctx.Context())
		span.SetAttributes(attribute.String("request_id", requestID))

		// Define a new struct
		req := new(request.FactorialRequest)

		// Binds the request body to the struct
		if err := ctx.BodyParser(req); err != nil {
			logger.WithContext(spanCtx).Warn("failed to parse request body",
				zap.Error(err),
				zap.String(logger.FieldOperation, "parse_request_body"),
			)

			span.SetAttributes(attribute.String("error.type", "invalid_input"))

			return ctx.Status(http.StatusBadRequest).JSON(&fiber.Map{
				"error": InvalidFactorialInput,
			})
		}

		if req.Input == nil {
			logger.WithContext(spanCtx).Warn("input is required",
				zap.String(logger.FieldOperation, "validate_input"),
			)

			span.SetAttributes(attribute.String("error.type", "input_required"))

			return ctx.Status(http.StatusUnprocessableEntity).JSON(&fiber.Map{
				"error": InputIsRequired,
			})
		}

		input := big.NewInt(0)
		input, ok := input.SetString(*req.Input, base10)
		if !ok {
			logger.WithContext(spanCtx).Warn("invalid input format",
				zap.String("input_value", *req.Input),
				zap.String(logger.FieldOperation, "validate_input"),
			)

			span.SetAttributes(attribute.String("error.type", "invalid_input_format"))

			return ctx.Status(http.StatusBadRequest).JSON(&fiber.Map{
				"error": InvalidFactorialInput,
			})
		}

		logger.WithContext(spanCtx).Info("processing factorial calculation request",
			zap.String("input", input.String()),
			zap.String(logger.FieldOperation, "calculate_factorial"),
		)

		span.SetAttributes(attribute.String("input", input.String()))
		factorial, err := h.factorialService.Calculate(spanCtx, input)

		if err != nil {
			if errors.Is(err, pkg.ErrNumberTooSmall) {
				logger.WithContext(spanCtx).Warn("input too small",
					zap.String("input", input.String()),
					zap.String(logger.FieldOperation, "calculate_factorial"),
				)

				return ctx.Status(http.StatusBadRequest).JSON(&fiber.Map{
					"error": InvalidFactorialInput,
				})
			}
			if errors.Is(err, pkg.ErrNumberTooLarge) {
				logger.WithContext(spanCtx).Warn("input too large",
					zap.String("input", input.String()),
					zap.String(logger.FieldOperation, "calculate_factorial"),
				)

				return ctx.Status(http.StatusBadRequest).JSON(&fiber.Map{
					"error": MaxInputExceeded,
				})
			}

			logger.WithContext(spanCtx).Error("factorial calculation failed",
				zap.Error(err),
				zap.String("input", input.String()),
				zap.String(logger.FieldOperation, "calculate_factorial"),
			)

			return ctx.Status(http.StatusInternalServerError).JSON(&fiber.Map{
				"error": InternalServerError,
			})
		}

		logger.WithContext(spanCtx).Info("factorial calculation completed successfully",
			zap.String("input", input.String()),
			zap.Int("output_length", len(factorial.String())),
			zap.String(logger.FieldOperation, "calculate_factorial"),
		)

		return ctx.JSON(fiber.Map{
			"factorial": factorial.String(),
		})
	}
}
