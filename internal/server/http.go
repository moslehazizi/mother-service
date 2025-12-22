package server

import (
	"fmt"
	"log"
	"mother-service/config"
	"mother-service/internal/server/handler"
	"mother-service/internal/usecase"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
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

	app.Use(
		cors.New(),
	)

	factorialService := usecase.NewFactorialService(nil)

	apiV1 := app.Group("/api/v1")
	// Register Patient APIs
	handler.Route(apiV1, factorialService)

	// TODO : remove it
	c.Server.Port = 8080
	log.Printf("🚀 Fiber server started on :%d\n", c.Server.Port)
	return app.Listen(fmt.Sprintf(":%d", c.Server.Port))
}
