package main

import (
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/jerannn24/backend/internal/database"
	"github.com/jerannn24/backend/internal/modules/auth"
)

func main() {
	db, err := database.Connect()
	if err != nil {
		log.Fatal("Failed to connect to the database:", err)
	}
	defer db.Close()

	app := fiber.New()

	authRepo := auth.NewRepository(db)
	authService := auth.NewService(authRepo)
	authHandler := auth.NewHandler(authService)

	auth.RegisterRoutes(app, authHandler)

	// protected := app.Group("/api", auth.Authentication(authRepo))

	 if err := app.Listen(":8080"); err != nil {
        log.Fatal("Failed to start server:", err)
    }
}
