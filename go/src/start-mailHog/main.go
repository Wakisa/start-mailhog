package main

import (
	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()

	// Register API routes
	registerRoutes(app)

	// Start the server
	app.Listen(":3000")
}
