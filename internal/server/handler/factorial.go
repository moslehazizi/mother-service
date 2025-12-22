package handler

import (
	"mother-service/internal/server/dto/request"
	"mother-service/internal/usecase"

	"github.com/gofiber/fiber/v2"
)


func Route(apiV1 fiber.Router, factorialService usecase.FactorialService) {
	v1Auth := apiV1.Group("/factorial")
	v1Auth.Post("/calc", factorialHandler(factorialService))
}


func factorialHandler(factorialService usecase.FactorialService) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		// Define a new struct
		req := new(request.FactorialRequest)

		// Binds the request body to the struct
		if err := ctx.BodyParser(req); err != nil {
			return err
		}

		factorial, err := factorialService.CaculateAndSave(ctx.Context(), req.Input)
		if err != nil {
			return err
		}

		return ctx.JSON(fiber.Map{
			"factorial": factorial,
		})
	}
}
