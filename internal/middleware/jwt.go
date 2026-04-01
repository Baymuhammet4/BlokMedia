package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

type SignedDetails struct {
	UserID string `json:"user_id"`
	jwt.RegisteredClaims
}

// GetJwtClaims is used for get user details: user_id and role.
func GetFiberJwtClaims(c *fiber.Ctx) *SignedDetails {
	claims := c.Locals("claims").(*SignedDetails)

	return claims
}
