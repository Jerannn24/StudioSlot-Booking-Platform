package auth

import "github.com/gofiber/fiber/v3"

func RegisterRoutes(app *fiber.App, handler *Handler) {
	app.Post("/auth/login", handler.Login)
	app.Post("/auth/register", handler.Register)
	app.Post("/auth/logout", handler.Logout)
}
