package main

import (
	"log"

	"github.com/gofiber/fiber/v3"

	"myfiberapp/data"
	"myfiberapp/models"
	"myfiberapp/routes"
)

func main() {
	data.ConnectDatabase()

	err := data.DB.AutoMigrate(&models.User{})
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	app := fiber.New()

	routes.UserRoutes(app)

	log.Fatal(app.Listen(":3000"))
}
