package main

import (
	"healthy-habits-api/internal/core/services"
	"healthy-habits-api/internal/infrastructure/config"
	"healthy-habits-api/internal/infrastructure/http/handlers"
	"healthy-habits-api/internal/infrastructure/persistence"

	"github.com/gofiber/fiber/v2"
)

func main() {
	db := config.InitDB()
	hanbitRepo := persistence.NewHabitRepository(db)
	habitService := services.NewHabitService(hanbitRepo)
	habitHandler := handlers.NewHabitHandler(habitService)

	categoryRepo := persistence.NewCategoryRepository(db)
	categoryService := services.NewCategoryService(categoryRepo)
	categoryHandler := handlers.NewCategoryHandler(categoryService)

	app := fiber.New()

	app.Get("/habits", habitHandler.GetAll)
	app.Get("/habits/:id", habitHandler.GetByID)
	app.Post("/habits", habitHandler.Create)
	app.Delete("/habits/:id", habitHandler.Delete)

	app.Get("/categories", categoryHandler.GetAll)
	app.Get("/categories/:id", categoryHandler.GetByID)
	app.Post("/categories", categoryHandler.Create)
	app.Delete("/categories/:id", categoryHandler.Delete)

	app.Listen(":5000")
}
