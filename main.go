package main

import (
	"log"

	"github.com/gofiber/fiber/v3"

	"myfiberapp/routes"
)

func main() {
	app := fiber.New()

	routes.UserRoutes(app)

	log.Fatal(app.Listen(":3000"))
}
