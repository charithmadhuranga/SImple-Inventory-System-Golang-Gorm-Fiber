package routes

import (
	"inventory-api/internal/handlers"

	"github.com/gofiber/fiber/v2"
)

func Register(app *fiber.App) {
	api := app.Group("/api")
	v1 := api.Group("/v1")

	// Items
	v1.Get("/items", handlers.GetItems)
	v1.Get("/items/:id", handlers.GetItem)
	v1.Post("/items", handlers.CreateItem)
	v1.Patch("/items/:id", handlers.UpdateItem)
	v1.Delete("/items/:id", handlers.DeleteItem)
	v1.Post("/items/:id/stock", handlers.AdjustStock)

	// Categories
	v1.Get("/categories", handlers.GetCategories)
	v1.Post("/categories", handlers.CreateCategory)
	v1.Get("/categories/:id", handlers.GetCategory)
	v1.Delete("/categories/:id", handlers.DeleteCategory)
}
