package main

import (
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func getPort() string {
	port := os.Getenv("PORT")
	if port == "" {
		port = ":8800"
	} else {
		port = ":" + port
	}
	return port
}

func main() {
	app := fiber.New()
	app.Use(logger.New())
	app.Static("/", "dist")
	app.Listen(getPort())
}
