package studio

import "github.com/gofiber/fiber/v3"

func StudioRoutes(app fiber.Router, handler *Handler) {
	studios := app.Group("/studio")
	studios.Get("/:studioID", handler.GetStudioByID)
	studios.Get("/", handler.GetAllStudios)
}	
