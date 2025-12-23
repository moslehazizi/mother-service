package server

import (
	"fmt"
	"log"
	"mother-service/config"
	"mother-service/internal/server/handler"
	"mother-service/internal/usecase"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

func Serve() error {

	c, err := config.Load()
	fmt.Println("---c: ", c)
	if err != nil {
		log.Fatalf("could not load configuration %s\n", err.Error())
	}

	app := fiber.New(fiber.Config{
		BodyLimit: 4 * 1024 * 1024, // 4 MB
	})

	// Global middlewares
	app.Use(cors.New())

	// 🔒 Rate Limiter (GLOBAL)
	app.Use(limiter.New(limiter.Config{
		Max:        50000,           // max requests
		Expiration: 1 * time.Minute, // per minute
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP() // rate limit per IP
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "Too many requests, please try again later",
			})
		},
	}))

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders: "*",
	}))

	factorialService := usecase.NewFactorialService(nil)
	h := handler.NewFactorialHandler(factorialService)

	apiV1 := app.Group("/api/v1")

	// Register APIs
	apiV1.Post("/factorial/calc", h.Calculate())

	// TODO : remove it
	c.Server.Port = 8080
	log.Printf("🚀 Fiber server started on :%d\n", c.Server.Port)
	return app.Listen(fmt.Sprintf(":%d", c.Server.Port))
}
