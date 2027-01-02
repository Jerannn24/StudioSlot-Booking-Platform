package studio

import (
	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetStudioByID(c fiber.Ctx) error {
	studioID := c.Params("studioID")

	studio, err := h.service.GetStudioByID(c.Context(), studioID)

	if err != nil {
		if err == ErrStudioNotFound {
			return fiber.ErrNotFound
		}

		return fiber.ErrInternalServerError
	}

	return c.JSON(studio)
}

func (h *Handler) GetAllStudios(c fiber.Ctx) error {
	studios, err := h.service.GetAllStudios(c.Context())

	if err != nil {
		return fiber.ErrInternalServerError
	}

	return c.JSON(studios)
}
