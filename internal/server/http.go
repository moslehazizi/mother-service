package server

import (
	"context"
	"fmt"
	"log"
	"mother-service/config"
	"mother-service/internal/provider"
	"mother-service/internal/repository/postgres"
	"mother-service/internal/server/handler"
	"mother-service/internal/usecase"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/segmentio/kafka-go"
)

func Serve(ctx context.Context, cfg *config.Config) error {
	app := fiber.New(fiber.Config{
		BodyLimit:    cfg.Server.PostBodyLimit,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	})

	// Global middlewares
	app.Use(cors.New())

	// 🔒 Rate Limiter (GLOBAL)
	app.Use(limiter.New(limiter.Config{
		Max:        cfg.Server.RateLimitMaxRequest,         // max requests
		Expiration: cfg.Server.RateLimitExpirationDuration, // per minute
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP() // rate limit per IP
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "Too many requests, please try again later",
			})
		},
	}))

	// app.Use(cors.New(cors.Config{
	// 	AllowOrigins: "*",
	// 	AllowMethods: "GET,POST,PUT,DELETE,PATCH,OPTIONS",
	// 	AllowHeaders: "*",
	// }))

	kafkaWriter := &kafka.Writer{
		Addr: kafka.TCP(fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)),
	}
	eventProducer := provider.NewKafkaEventProducer(kafkaWriter)
	defer kafkaWriter.Close()

	db, err := postgres.OpenConnection(ctx, cfg.Postgres)
	if err != nil {
		return fmt.Errorf("could not connect to postgres: %w", err)
	}

	repository := postgres.NewFactorialRepository(db)

	factorialService := usecase.NewFactorialService(repository, eventProducer)
	h := handler.NewFactorialHandler(factorialService)

	apiV1 := app.Group("/api/v1")

	// Register APIs
	apiV1.Post("/factorial/calc", h.Calculate())

	log.Printf("🚀 Fiber server started on :%d\n", cfg.Server.Port)

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	if err := app.Listen(addr); err != nil {
		return fmt.Errorf("fiber listen on %s failed: %w", addr, err)
	}

	return nil
}
