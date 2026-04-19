package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type SignedDetails struct {
	UserID string `json:"user_id"`
	jwt.RegisteredClaims
}

// GetFiberJwtClaims - token-dan claim-lary al
func GetFiberJwtClaims(c *fiber.Ctx) *SignedDetails {
	claims, ok := c.Locals("claims").(*SignedDetails)
	if !ok {
		return nil
	}
	return claims
}

// GetUserIDFromFiber - JWT-den userID (UUID) al
func GetUserIDFromFiber(c *fiber.Ctx) (uuid.UUID, error) {
	claims := GetFiberJwtClaims(c)
	if claims == nil {
		return uuid.Nil, fiber.NewError(fiber.StatusUnauthorized, "token tapylmady")
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return uuid.Nil, fiber.NewError(fiber.StatusUnauthorized, "nädogry user_id")
	}
	return userID, nil
}
