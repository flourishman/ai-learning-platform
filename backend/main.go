package main

import (
	"backend/database"
	"log"

	"github.com/gofiber/fiber/v2"
)

func main() {
	database.ConnectDatabase()

	app := fiber.New()

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Backend is running")
	})

	log.Fatal(app.Listen(":5000"))
}
