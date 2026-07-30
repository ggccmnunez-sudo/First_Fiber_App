package routes

import (
	"github.com/gofiber/fiber/v3"

	"myfiberapp/handlers"
)

func UserRoutes(app *fiber.App) {
	app.Get("/users", handlers.GetUsers)
	app.Get("/users/:id", handlers.GetUser)

	app.Post("/users", handlers.CreateUser)

	app.Put("/users/:id", handlers.UpdateUser)

	app.Patch("/users/:id", handlers.PatchUser)

	app.Delete("/users/:id", handlers.DeleteUser)
}
