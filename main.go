package main

import (
	"log"
	"os"

	_ "inventory-api/docs" // swagger docs (auto-generated)
	"inventory-api/internal/database"
	"inventory-api/internal/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/swagger"
)

// @title Inventory API
// @version 1.0
// @description A simple inventory management REST API built with Fiber.
// @contact.name API Support
// @contact.email support@example.com
// @host localhost:3000
// @BasePath /api/v1
func main() {
	// load env (optional)
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	// init DB
	if err := database.ConnectAndMigrate("inventory.db"); err != nil {
		log.Fatal(err)
	}

	app := fiber.New(fiber.Config{
		AppName: "Inventory API",
	})

	// middleware
	app.Use(logger.New())
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}))

	// health
	app.Get("/healthz", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// swagger UI
	app.Get("/swagger/*", swagger.HandlerDefault) // default /swagger/index.html

	// routes
	routes.Register(app)

	log.Printf("listening on :%s", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatal(err)
	}
}
