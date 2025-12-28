package handler

import (
	"errors"
	"fmt"
	"math/big"
	"mother-service/config"
	"mother-service/internal/server/dto/request"
	"mother-service/internal/usecase"
	"mother-service/pkg"
	"net/http"

	"github.com/gofiber/fiber/v2"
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

func (h *FactorialHandler) Calculate() fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		// Define a new struct
		req := new(request.FactorialRequest)

		// Binds the request body to the struct
		if err := ctx.BodyParser(req); err != nil {
			return ctx.Status(http.StatusBadRequest).JSON(&fiber.Map{
				"error": InvalidFactorialInput,
			})
		}

		if req.Input == nil {
			return ctx.Status(http.StatusUnprocessableEntity).JSON(&fiber.Map{
				"error": InputIsRequired,
			})
		}

		input := big.NewInt(0)
		input, ok := input.SetString(*req.Input, base10)
		if !ok {
			return ctx.Status(http.StatusBadRequest).JSON(&fiber.Map{
				"error": InvalidFactorialInput,
			})
		}
		factorial, err := h.factorialService.Calculate(ctx.Context(), input, h.config.Kafka.DatabaseTopic)

		if err != nil {
			if errors.Is(err, pkg.ErrNumberTooSmall) {
				return ctx.Status(http.StatusBadRequest).JSON(&fiber.Map{
					"error": InvalidFactorialInput,
				})
			}
			if errors.Is(err, pkg.ErrNumberTooLarge) {
				return ctx.Status(http.StatusBadRequest).JSON(&fiber.Map{
					"error": MaxInputExceeded,
				})
			}

			return ctx.Status(http.StatusInternalServerError).JSON(&fiber.Map{
				"error": InternalServerError,
			})
		}

		return ctx.JSON(fiber.Map{
			"factorial": factorial.String(),
		})
	}
}
