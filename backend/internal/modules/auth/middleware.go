package auth

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/gofiber/fiber/v3"
)

func Authentication(repo *Repository) fiber.Handler {
	return func(c fiber.Ctx) error {
		authorization := c.Get("Authorization")

		if len(authorization) <= 7 || authorization[:7] != "Bearer " {
			return fiber.ErrUnauthorized
		}

		token := authorization[7:]

		hash := sha256.Sum256([]byte(token))
		tokenHash := hex.EncodeToString(hash[:])

		userID, err := repo.FindValidSession(c.Context(), tokenHash)

		if err != nil {
			return fiber.ErrUnauthorized
		}

		c.Locals("userID", userID)

		return c.Next()
	}
}

// func AuthorizeGroup(repo *Repository, groupID string) fiber.Handler {
// 	return func(c fiber.Ctx) error {
// 		userID := c.Locals("userID").(string)

// 		isAuthorized, err := repo.IsUserInGroup(c.Context(), userID, groupID)

// 		if err != nil {
// 			return fiber.ErrInternalServerError
// 		}

// 		if !isAuthorized {
// 			return fiber.ErrForbidden
// 		}

// 		return c.Next()
// 	}
// }
