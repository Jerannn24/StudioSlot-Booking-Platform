package auth

import (
	"errors"
	"log"

	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) Login(c fiber.Ctx) error {

	var req LoginRequest

	if err := c.Bind().Body(&req); err != nil {
		return fiber.ErrBadRequest
	}

	user, token, err := h.service.Login(c.Context(), req.Email, req.Password)

	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			return fiber.NewError(fiber.ErrUnauthorized.Code, "Invalid email or password")
		}

		return fiber.ErrInternalServerError
	}

	return c.JSON(fiber.Map{
		"id":    user.ID,
		"email": user.Email,
		"token": token,
	})
}

func (h *Handler) Register(c fiber.Ctx) error {
    var req RegisterRequest

    if err := c.Bind().Body(&req); err != nil {
        log.Println("Register binding error:", err)

        return c.Status(400).JSON(fiber.Map{
            "message": "Invalid request body",
        })
    }

    user, err := h.service.Register(c.Context(), req.Email, req.Password)

    if err != nil {
        log.Println("Register service error:", err)

        switch {
        case errors.Is(err, ErrInvalidInput):
            return c.Status(400).JSON(fiber.Map{
                "message": "Email and password cannot be empty",
            })

        case errors.Is(err, ErrWeakPassword):
            return c.Status(400).JSON(fiber.Map{
                "message": "Password must be at least 8 characters long",
            })

        case errors.Is(err, ErrEmailAlreadyExists):
            return c.Status(409).JSON(fiber.Map{
                "message": "Email already registered",
            })

        default:
            return c.Status(500).JSON(fiber.Map{
                "message": "Registration failed",
            })
        }
    }

    return c.Status(201).JSON(user)
}

func (h *Handler) Logout(c fiber.Ctx) error {
	authorization := c.Get("Authorization")
	if len(authorization) <= 7 || authorization[:7] != "Bearer " {
		return fiber.ErrUnauthorized
	}

	token := authorization[7:]

	err := h.service.Logout(c.Context(), token)

	if err != nil {
		return fiber.ErrInternalServerError
	}

	return c.SendStatus(fiber.StatusOK)
}
