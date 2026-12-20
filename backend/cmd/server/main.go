package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/jerannn24/backend/internal/config"
)

func main() {
	config.Load()

	app := fiber.New()

	port := os.Getenv("BACKEND_PORT")
	if port == "" {
		port = "8080"
	}

	log.Fatal(app.Listen(":" + port))
}
